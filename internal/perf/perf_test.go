package perf

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

func ms(v ...int) []time.Duration {
	out := make([]time.Duration, len(v))
	for i, n := range v {
		out[i] = time.Duration(n) * time.Millisecond
	}
	return out
}

// Nearest rank: the p-th percentile of n sorted samples is the ceil(p*n)-th.
func TestPercentileIsNearestRank(t *testing.T) {
	s := ms(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20)
	for _, c := range []struct {
		p    float64
		want int
	}{{0.50, 10}, {0.95, 19}, {0.99, 20}, {1, 20}, {0.01, 1}} {
		if got := Percentile(s, c.p); got != time.Duration(c.want)*time.Millisecond {
			t.Errorf("p%v of 1..20 ms = %v, want %d ms", c.p*100, got, c.want)
		}
	}
	if got := Percentile(ms(7), 0.95); got != 7*time.Millisecond {
		t.Errorf("one sample: %v", got)
	}
	if got := Percentile(nil, 0.95); got != 0 {
		t.Errorf("no samples: %v", got)
	}
}

func TestSummariseSortsACopy(t *testing.T) {
	in := ms(30, 10, 20)
	s := Summarise(Class{Dates: Stored, Tier: Boundary, Axis: view.AxisNIST}, in)
	if s.Count != 3 || s.P50 != 20*time.Millisecond || s.Max != 30*time.Millisecond {
		t.Errorf("%+v", s)
	}
	if in[0] != 30*time.Millisecond {
		t.Error("Summarise reordered its input")
	}
}

func gate() Gate { return Gate{Threshold: 300 * time.Millisecond, Min: 20} }

func twenty(slowest int) []time.Duration {
	s := ms(1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1)
	s[18], s[19] = time.Duration(slowest)*time.Millisecond, time.Duration(slowest)*time.Millisecond
	return s
}

func TestTheGateJudgesTheNinetyFifthPercentile(t *testing.T) {
	c := Class{Dates: Live, Tier: Boundary, Axis: view.AxisKSI}
	with := func(s []time.Duration) Result {
		all := map[Class][]time.Duration{}
		for _, k := range Classes {
			all[k] = twenty(1)
		}
		all[c] = s
		return Result{Samples: all}
	}
	// Two slow samples in twenty: p95 is the 19th, which is slow.
	v := gate().Judge(with(twenty(300)))
	if v.Pass || len(v.Reasons) != 1 || !strings.Contains(v.Reasons[0], "p95 300ms") {
		t.Errorf("p95 of 300 ms: %v", v.Reasons)
	}
	// One slow sample in twenty: p95 is fast, and the gate passes.
	s := twenty(1)
	s[19] = time.Second
	if v := gate().Judge(with(s)); !v.Pass {
		t.Errorf("a single outlier above p95 failed the gate: %v", v.Reasons)
	}
}

func TestTheGateRefusesTooFewSamples(t *testing.T) {
	c := Class{Dates: Stored, Tier: Above, Axis: view.AxisNIST}
	v := gate().Judge(Result{Samples: map[Class][]time.Duration{c: ms(1, 1, 1)}})
	if v.Pass || !strings.Contains(strings.Join(v.Reasons, ";"), "3 requests") {
		t.Errorf("%+v", v)
	}
	// A class with no samples at all is a measurement that did not happen.
	v = gate().Judge(Result{Samples: map[Class][]time.Duration{}})
	if v.Pass {
		t.Errorf("no samples passed: %+v", v)
	}
}

func TestTheGateRefusesFailedRequests(t *testing.T) {
	all := map[Class][]time.Duration{}
	for _, c := range Classes {
		all[c] = twenty(1)
	}
	if v := gate().Judge(Result{Samples: all}); !v.Pass {
		t.Fatalf("premise: %v", v.Reasons)
	}
	if v := gate().Judge(Result{Samples: all, Failures: []string{"GET x: 500"}}); v.Pass {
		t.Error("a failed request passed the gate")
	}
}

// fakeHorizon serves the three endpoints the gate reads: an organization
// holding the boundary, and a heat whose latency the test chooses per tier.
// A system has no heat, as in the real API.
type fakeHorizon struct {
	systems      int
	noParent     bool
	boundaryCost time.Duration
	aboveCost    time.Duration
	// ksiCost is added to every KSI heat; wrongAxis answers the 800-53 heat
	// whatever axis is asked for.
	ksiCost   time.Duration
	wrongAxis bool
	status    int
	emptyHeat bool
	requests  atomic.Int64
}

func (f *fakeHorizon) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /mock/personas", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode([]view.Persona{
			{ID: "prod-ao", NodeUUID: "b", NodeType: "boundary"},
			{ID: "other-ao", NodeUUID: "o", NodeType: "boundary"},
		})
	})
	mux.HandleFunc("GET /v1/tree", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(api.PersonaHeader) == "other-ao" {
			_ = json.NewEncoder(w).Encode(tree.Node{ID: "o", Name: "Other", NodeType: tree.Boundary})
			return
		}
		b := &tree.Node{ID: "b", Name: "Production Platform", NodeType: tree.Boundary}
		for i := range f.systems {
			b.Children = append(b.Children, &tree.Node{ID: "s" + string(rune('a'+i)), NodeType: tree.System})
		}
		if f.noParent {
			_ = json.NewEncoder(w).Encode(b)
			return
		}
		_ = json.NewEncoder(w).Encode(tree.Node{ID: "org", NodeType: tree.Organization, Children: []*tree.Node{b}})
	})
	mux.HandleFunc("GET /v1/nodes/{id}/heat", func(w http.ResponseWriter, r *http.Request) {
		f.requests.Add(1)
		if r.URL.Query().Get("horizon") == "" {
			http.Error(w, "no horizon", http.StatusBadRequest)
			return
		}
		// The axis answered is one of the two the fake knows, never the
		// request's text echoed back.
		axis := "800-53"
		if r.URL.Query().Get("axis") == "ksi" && !f.wrongAxis {
			axis = "ksi"
			time.Sleep(f.ksiCost)
		}
		switch r.PathValue("id") {
		case "b":
			time.Sleep(f.boundaryCost)
		case "org":
			time.Sleep(f.aboveCost)
		default:
			http.NotFound(w, r)
			return
		}
		if f.status != 0 {
			w.WriteHeader(f.status)
		}
		rows := 1 // the organization's one boundary
		if r.PathValue("id") == "b" {
			rows = f.systems
		}
		if f.emptyHeat {
			rows = 0
		}
		_, _ = w.Write([]byte(`{"axis":"` + axis + `","rows":[` + strings.TrimSuffix(strings.Repeat(`{},`, rows), ",") + `]}`))
	})
	return mux
}

func options(base string) Options {
	today := time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC)
	return Options{
		Base: base, Boundary: "Production Platform", Today: today,
		Stored: []int{0, 7}, Live: []int{3}, Min: 10, Client: http.DefaultClient,
	}
}

func TestRunMeasuresEachClassAndOnlyTheTargetBoundary(t *testing.T) {
	f := &fakeHorizon{systems: 3}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	r, err := Run(context.Background(), options(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range Classes {
		if n := len(r.Samples[c]); n < 10 {
			t.Errorf("%v: %d samples", c, n)
		}
	}
	if len(r.Personas) != 1 || r.Personas[0] != "prod-ao" {
		t.Errorf("personas %v: only those who see the target boundary", r.Personas)
	}
	if v := (Gate{Threshold: 300 * time.Millisecond, Min: 10}).Judge(r); !v.Pass {
		t.Errorf("a fast server failed: %v", v.Reasons)
	}
}

// A fast organization heat must not hide a slow boundary heat: each tier is
// judged on its own.
func TestASlowBoundaryFailsBesideAFastOrganization(t *testing.T) {
	f := &fakeHorizon{systems: 26, boundaryCost: 40 * time.Millisecond}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	r, err := Run(context.Background(), options(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	v := (Gate{Threshold: 30 * time.Millisecond, Min: 10}).Judge(r)
	if v.Pass {
		t.Fatalf("a slow boundary passed: %+v", v.Summaries)
	}
	if !strings.Contains(strings.Join(v.Reasons, ";"), "boundary") {
		t.Errorf("reasons %v do not name the boundary tier", v.Reasons)
	}
}

// A fast 800-53 heat must not hide a slow KSI heat: each axis is judged on
// its own (#19, P2-5).
func TestASlowKSIAxisFailsBesideAFast80053Axis(t *testing.T) {
	f := &fakeHorizon{systems: 3, ksiCost: 40 * time.Millisecond}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	r, err := Run(context.Background(), options(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	v := (Gate{Threshold: 30 * time.Millisecond, Min: 10}).Judge(r)
	if v.Pass {
		t.Fatalf("a slow KSI axis passed: %+v", v.Summaries)
	}
	for _, reason := range v.Reasons {
		if !strings.Contains(reason, "ksi axis") {
			t.Errorf("an 800-53 class failed, or a reason does not name the axis: %s", reason)
		}
	}
}

// A heat on the wrong axis is not an answer to the question asked.
func TestRunRefusesAHeatOnTheWrongAxis(t *testing.T) {
	f := &fakeHorizon{systems: 2, wrongAxis: true}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	r, err := Run(context.Background(), options(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Failures) == 0 || !strings.Contains(r.Failures[0], `"800-53" axis`) {
		t.Fatalf("an 800-53 heat was accepted for axis=ksi: %v", r.Failures)
	}
}

func TestRunRecordsFailedRequests(t *testing.T) {
	f := &fakeHorizon{systems: 2, status: http.StatusInternalServerError}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	r, err := Run(context.Background(), options(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Failures) == 0 {
		t.Fatal("500s were not recorded as failures")
	}
	if v := (Gate{Threshold: time.Second, Min: 1}).Judge(r); v.Pass {
		t.Error("a server answering 500 passed")
	}
}

// A 200 is not an answer unless it is the heat: one row per child.
func TestRunRefusesAnEmptyHeat(t *testing.T) {
	f := &fakeHorizon{systems: 3, emptyHeat: true}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	r, err := Run(context.Background(), options(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Failures) == 0 || !strings.Contains(r.Failures[0], "0 rows") {
		t.Fatalf("an empty heat was accepted: %v", r.Failures)
	}
}

func TestRunRefusesAnAbsentBoundary(t *testing.T) {
	f := &fakeHorizon{systems: 1}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	o := options(srv.URL)
	o.Boundary = "No Such Boundary"
	if _, err := Run(context.Background(), o); err == nil {
		t.Error("measured nothing and reported no error")
	}
}

// A class with no requests to make can never reach its minimum: Run must say
// so, not wait for samples that cannot come.
func TestRunRefusesAClassWithNothingToMeasure(t *testing.T) {
	f := &fakeHorizon{systems: 2, noParent: true}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := Run(ctx, options(srv.URL))
	if err == nil || !strings.Contains(err.Error(), "above tier") {
		t.Errorf("a boundary with nothing above it: %v", err)
	}
	o := options(srv.URL)
	o.Live = nil
	f.noParent = false
	if _, err := Run(ctx, o); err == nil || !strings.Contains(err.Error(), "live dates") {
		t.Errorf("no live dates: %v", err)
	}
}

// Concurrent samples are reported, never judged: the criterion names no
// concurrency.
func TestConcurrentSamplesAreReportedNotJudged(t *testing.T) {
	all := map[Class][]time.Duration{}
	for _, c := range Classes {
		all[c] = twenty(1)
	}
	slow := map[Class][]time.Duration{{Stored, Boundary, view.AxisNIST}: twenty(5000)}
	v := gate().Judge(Result{Samples: all, Concurrent: slow, Concurrency: 8})
	if !v.Pass || len(v.Concurrent) != 1 || !strings.Contains(v.Markdown(), "8 concurrent clients") {
		t.Errorf("%+v", v)
	}
}

func TestRunMeasuresConcurrentlyWhenAsked(t *testing.T) {
	f := &fakeHorizon{systems: 2}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	o := options(srv.URL)
	o.Concurrency = 4
	r, err := Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for c, s := range r.Concurrent {
		if c.Tier != Boundary {
			t.Errorf("concurrent samples in the %v", c)
		}
		n += len(s)
	}
	if n != 4*o.Min { // both dates on both axes
		t.Errorf("%d concurrent samples, want %d", n, 4*o.Min)
	}
}

func TestTheWarmUpIsNotTimed(t *testing.T) {
	f := &fakeHorizon{systems: 1}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	r, err := Run(context.Background(), options(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	timed := 0
	for _, s := range r.Samples {
		timed += len(s)
	}
	if served := int(f.requests.Load()); served <= timed {
		t.Errorf("%d served, %d timed: the warm-up pass was timed or skipped", served, timed)
	}
}

func TestMarkdownReportsEveryClass(t *testing.T) {
	all := map[Class][]time.Duration{}
	for _, c := range Classes {
		all[c] = twenty(1)
	}
	v := gate().Judge(Result{Samples: all, Personas: []string{"prod-ao"}})
	md := v.Markdown()
	for _, want := range []string{"stored", "live", "boundary", "above", "800-53", "ksi", "p95", "PASS"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}
