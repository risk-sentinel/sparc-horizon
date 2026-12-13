// Package perf measures the heat endpoint against the acceptance criterion in
// docs/09-acceptance.md: under 300 ms at p95 with 10,000 controls (#19, P2-6).
//
// It times real HTTP requests against a running `horizon serve`, so what is
// measured is what a caller gets: routing, the persona check, the
// materialiser, encoding. The requests are split into classes, and each class
// is judged on its own:
//
//   - by date: Stored dates are the materialiser's buckets, answered from the
//     cache; Live dates are not, and are computed on request. Gating only the
//     stored dates would measure the cache and flatter the engine.
//   - by tier: a boundary's heat has a row per system beneath it; an
//     organization's (or the federation's) has a row per child and rolls up
//     every boundary beneath it. A system has no heat of its own: it is a row
//     in its boundary's.
//   - by axis: 800-53 families, and KSI themes placed through the crosswalk
//     (#19, P2-5). The KSI heat files a control under every theme that
//     names it, so it is not the same work as the 800-53 heat, and it is
//     judged on its own (owner ruling 2026-12-12).
//
// A class with fewer samples than the minimum fails, as does any request that
// is not a 200: a measurement that did not happen is not a pass.
package perf

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// Dates says whether a request's date is a materialised bucket.
type Dates string

// Tier says whether a request's node is the boundary or above it.
type Tier string

const (
	Stored Dates = "stored"
	Live   Dates = "live"

	Boundary Tier = "boundary"
	Above    Tier = "above"
)

// Class is one judged population of requests.
type Class struct {
	Dates Dates
	Tier  Tier
	Axis  view.Axis
}

func (c Class) String() string {
	return string(c.Dates) + " dates, " + string(c.Tier) + " tier, " + string(c.Axis) + " axis"
}

// Classes are every judged class, in report order: each axis, and within it
// each tier and date.
var Classes = func() []Class {
	var out []Class
	for _, a := range view.Axes {
		out = append(out, Class{Stored, Boundary, a}, Class{Live, Boundary, a}, Class{Stored, Above, a}, Class{Live, Above, a})
	}
	return out
}()

// Percentile is the nearest-rank p-th percentile (0 < p <= 1) of sorted: the
// ceil(p*n)-th smallest sample. It is a sample that was observed, never an
// interpolation between two.
func Percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p * float64(len(sorted))))
	rank = max(1, min(rank, len(sorted)))
	return sorted[rank-1]
}

// Summary describes one class's samples.
type Summary struct {
	Class              Class
	Count              int
	P50, P95, P99, Max time.Duration
}

// Summarise sorts a copy of samples and describes them.
func Summarise(c Class, samples []time.Duration) Summary {
	s := slices.Clone(samples)
	slices.Sort(s)
	out := Summary{Class: c, Count: len(s)}
	if len(s) > 0 {
		out.P50, out.P95, out.P99, out.Max = Percentile(s, 0.50), Percentile(s, 0.95), Percentile(s, 0.99), s[len(s)-1]
	}
	return out
}

// Result is what Run measured.
type Result struct {
	Samples map[Class][]time.Duration
	// Concurrent are the boundary's samples under concurrent load.
	// They are reported and never judged: the criterion names no concurrency.
	Concurrent  map[Class][]time.Duration
	Concurrency int
	Failures    []string
	Personas    []string
	Nodes       int
}

// Gate is the pass rule.
type Gate struct {
	// Threshold is the p95 every class must be under.
	Threshold time.Duration
	// Min is the fewest samples a class may be judged on.
	Min int
}

// Verdict is the gate's decision and the numbers behind it.
type Verdict struct {
	Pass       bool
	Reasons    []string
	Summaries  []Summary
	Concurrent []Summary
	Gate       Gate
	Result     Result
}

// Judge applies the gate to every class.
func (g Gate) Judge(r Result) Verdict {
	v := Verdict{Gate: g, Result: r}
	for _, c := range Classes {
		s := Summarise(c, r.Samples[c])
		v.Summaries = append(v.Summaries, s)
		switch {
		case s.Count < g.Min:
			v.Reasons = append(v.Reasons, fmt.Sprintf("%v: %d requests, fewer than the %d required", c, s.Count, g.Min))
		case s.P95 >= g.Threshold:
			v.Reasons = append(v.Reasons, fmt.Sprintf("%v: p95 %v is not under %v", c, s.P95.Round(time.Microsecond), g.Threshold))
		}
		if cs, ok := r.Concurrent[c]; ok {
			v.Concurrent = append(v.Concurrent, Summarise(c, cs))
		}
	}
	if n := len(r.Failures); n > 0 {
		v.Reasons = append(v.Reasons, fmt.Sprintf("%d requests failed, first: %s", n, r.Failures[0]))
	}
	v.Pass = len(v.Reasons) == 0
	return v
}

// Markdown is the verdict as a job summary.
func (v Verdict) Markdown() string {
	var b strings.Builder
	result := "PASS"
	if !v.Pass {
		result = "FAIL"
	}
	fmt.Fprintf(&b, "## Performance gate (heat p95): %s\n\n", result)
	fmt.Fprintf(&b, "Threshold: p95 under %v in every class, at least %d requests each. Personas: %s. Nodes: %d.\n\n",
		v.Gate.Threshold, v.Gate.Min, strings.Join(v.Result.Personas, ", "), v.Result.Nodes)
	const header = "| Axis | Dates | Tier | Requests | p50 | p95 | p99 | Max |\n|---|---|---|---:|---:|---:|---:|---:|\n"
	b.WriteString(header)
	row := func(s Summary) {
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %s | %s | %s | %s |\n", s.Class.Axis, s.Class.Dates, s.Class.Tier, s.Count,
			msOf(s.P50), msOf(s.P95), msOf(s.P99), msOf(s.Max))
	}
	for _, s := range v.Summaries {
		row(s)
	}
	if len(v.Concurrent) > 0 {
		fmt.Fprintf(&b, "\nReported, not gated: the boundary with %d concurrent clients.\n\n", v.Result.Concurrency)
		b.WriteString(header)
		for _, s := range v.Concurrent {
			row(s)
		}
	}
	if len(v.Reasons) > 0 {
		b.WriteString("\n")
		for _, r := range v.Reasons {
			fmt.Fprintf(&b, "- %s\n", r)
		}
	}
	return b.String()
}

func msOf(d time.Duration) string {
	return fmt.Sprintf("%.1f ms", float64(d)/float64(time.Millisecond))
}

// Options configure Run.
type Options struct {
	// Base is the server's URL, e.g. http://127.0.0.1:8080.
	Base string
	// Boundary is the name of the boundary node to measure. Every persona
	// that can see it is used, and the boundary and every node above it
	// that the persona sees is requested.
	Boundary string
	// Today is the server's today (`horizon serve -horizon`).
	Today time.Time
	// Stored are the materialiser's bucket offsets in days; Live are offsets
	// that are not buckets.
	Stored, Live []int
	// Min is the fewest samples to take in each class.
	Min int
	// Concurrency, above 1, also measures the boundary with that many
	// concurrent clients, for the report.
	Concurrency int
	Client      *http.Client
}

type target struct {
	persona, node string
	at            string
	class         Class
	// rows is how many rows the heat must have: one per child the persona's
	// tree shows. A 200 with an empty heat is not an answer.
	rows int
}

// Run measures the server: one untimed pass over every target, then timed
// passes over the targets of each class until every class has Min samples.
func Run(ctx context.Context, o Options) (Result, error) {
	targets, personas, nodes, err := plan(ctx, o)
	if err != nil {
		return Result{}, err
	}
	if err := covered(targets); err != nil {
		return Result{}, err
	}
	r := Result{Samples: map[Class][]time.Duration{}, Personas: personas, Nodes: nodes, Concurrency: o.Concurrency}

	// The warm-up: the first request for a stored date may find the cache
	// still warming and compute the answer; that is a cold start, not what
	// the criterion measures.
	for _, t := range targets {
		if _, err := fetch(ctx, o, t); err != nil {
			r.Failures = append(r.Failures, err.Error())
		}
	}
	for !enough(r.Samples, o.Min) {
		if sweep(ctx, o, targets, &r) {
			return r, nil
		}
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
	}
	if o.Concurrency > 1 {
		r.Concurrent = concurrent(ctx, o, targets, &r)
	}
	return r, nil
}

// covered refuses a plan with a class it has nothing to request in: that
// class could never reach its minimum.
func covered(targets []target) error {
	planned := map[Class]int{}
	for _, t := range targets {
		planned[t.class]++
	}
	for _, c := range Classes {
		if planned[c] == 0 {
			return fmt.Errorf("%w: nothing to request in the %v", ErrNothingToMeasure, c)
		}
	}
	return nil
}

// sweep times one request for each target whose class is still short of Min.
// It reports true when failures pass 100, and the run should stop.
func sweep(ctx context.Context, o Options, targets []target, r *Result) bool {
	for _, t := range targets {
		if len(r.Samples[t.class]) >= o.Min {
			continue
		}
		d, err := fetch(ctx, o, t)
		if err != nil {
			r.Failures = append(r.Failures, err.Error())
			if len(r.Failures) > 100 {
				return true
			}
			continue
		}
		r.Samples[t.class] = append(r.Samples[t.class], d)
	}
	return false
}

func enough(samples map[Class][]time.Duration, want int) bool {
	for _, c := range Classes {
		if len(samples[c]) < want {
			return false
		}
	}
	return true
}

// concurrent measures the boundary with o.Concurrency clients.
func concurrent(ctx context.Context, o Options, targets []target, r *Result) map[Class][]time.Duration {
	var work []target
	for _, t := range targets {
		if t.class.Tier == Boundary {
			work = append(work, t)
		}
	}
	out := map[Class][]time.Duration{}
	if len(work) == 0 {
		return out
	}
	boundaryClasses := 0
	for _, c := range Classes {
		if c.Tier == Boundary {
			boundaryClasses++
		}
	}
	q := &queue{work: work, total: o.Min * boundaryClasses}
	var wg sync.WaitGroup
	for range o.Concurrency {
		wg.Go(func() {
			for t, ok := q.take(); ok; t, ok = q.take() {
				d, err := fetch(ctx, o, t)
				q.record(r, out, t, d, err)
			}
		})
	}
	wg.Wait()
	return out
}

// queue hands concurrent clients their requests, total in all, cycling
// through work, and records what comes back.
type queue struct {
	mu    sync.Mutex
	work  []target
	total int
	next  int
}

func (q *queue) take() (target, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.next >= q.total {
		return target{}, false
	}
	t := q.work[q.next%len(q.work)]
	q.next++
	return t, true
}

func (q *queue) record(r *Result, out map[Class][]time.Duration, t target, d time.Duration, err error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err != nil {
		r.Failures = append(r.Failures, err.Error())
		return
	}
	out[t.class] = append(out[t.class], d)
}

// fetch times one heat request, to the last byte of the body, then checks
// outside the timed span that the body is the heat it should be, on the axis
// asked for.
func fetch(ctx context.Context, o Options, t target) (time.Duration, error) {
	u := o.Base + "/v1/nodes/" + url.PathEscape(t.node) + "/heat?horizon=" + t.at
	if t.class.Axis != view.AxisNIST {
		u += "&axis=" + url.QueryEscape(string(t.class.Axis))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set(api.PersonaHeader, t.persona)
	start := time.Now()
	resp, err := o.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("GET %s: %w", u, err)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	d := time.Since(start)
	_ = resp.Body.Close()
	if err != nil {
		return 0, fmt.Errorf("GET %s: %w", u, err)
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("GET %s as %s: %s", u, t.persona, resp.Status)
	}
	var heat struct {
		Axis string            `json:"axis"`
		Rows []json.RawMessage `json:"rows"`
	}
	if err := json.Unmarshal(body, &heat); err != nil {
		return 0, fmt.Errorf("GET %s: %w", u, err)
	}
	if heat.Axis != string(t.class.Axis) {
		return 0, fmt.Errorf("GET %s as %s: a heat on the %q axis", u, t.persona, heat.Axis)
	}
	if len(heat.Rows) != t.rows {
		return 0, fmt.Errorf("GET %s as %s: %d rows, and the tree shows %d children", u, t.persona, len(heat.Rows), t.rows)
	}
	return d, nil
}

// ErrNothingToMeasure reports a class Run has no requests for: a boundary
// with nothing above it, or no dates of a kind.
var ErrNothingToMeasure = errors.New("perf: a class has nothing to measure")

// ErrNoBoundary reports that no persona sees the boundary to be measured.
var ErrNoBoundary = errors.New("perf: no persona sees the boundary")

// plan lists the requests: for every persona that sees the boundary, the
// boundary and every ancestor it sees, at every date, on every axis.
func plan(ctx context.Context, o Options) ([]target, []string, int, error) {
	var personas []view.Persona
	if err := getJSON(ctx, o, o.Base+"/mock/personas", "", &personas); err != nil {
		return nil, nil, 0, err
	}
	var (
		out   []target
		names []string
		nodes int
	)
	for _, p := range personas {
		var root tree.Node
		if err := getJSON(ctx, o, o.Base+"/v1/tree", p.ID, &root); err != nil {
			return nil, nil, 0, err
		}
		picked := pick(&root, o.Boundary)
		if len(picked) == 0 {
			continue
		}
		names = append(names, p.ID)
		nodes = max(nodes, len(picked))
		for _, n := range picked {
			out = append(out, targetsOf(o, p.ID, n)...)
		}
	}
	if len(out) == 0 {
		return nil, nil, 0, fmt.Errorf("%w %q", ErrNoBoundary, o.Boundary)
	}
	return out, names, nodes, nil
}

// targetsOf are one persona's requests for one node: every date, on every
// axis.
func targetsOf(o Options, persona string, n *tree.Node) []target {
	tier := Above
	if n.NodeType == tree.Boundary {
		tier = Boundary
	}
	var out []target
	for _, axis := range view.Axes {
		for _, d := range o.Stored {
			out = append(out, target{persona, n.ID, o.Today.AddDate(0, 0, d).Format(view.DateLayout), Class{Stored, tier, axis}, len(n.Children)})
		}
		for _, d := range o.Live {
			out = append(out, target{persona, n.ID, o.Today.AddDate(0, 0, d).Format(view.DateLayout), Class{Live, tier, axis}, len(n.Children)})
		}
	}
	return out
}

// pick is the boundary named name and its ancestors, or nothing when the tree
// does not hold it.
func pick(n *tree.Node, name string) []*tree.Node {
	if n.NodeType == tree.Boundary && n.Name == name {
		return []*tree.Node{n}
	}
	for _, c := range n.Children {
		if below := pick(c, name); len(below) > 0 {
			return append([]*tree.Node{n}, below...)
		}
	}
	return nil
}

func getJSON(ctx context.Context, o Options, u, persona string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	if persona != "" {
		req.Header.Set(api.PersonaHeader, persona)
	}
	resp, err := o.Client.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", u, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", u, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(into)
}
