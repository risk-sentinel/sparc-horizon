// Package materialise stores each node's answers at its horizon buckets, so
// `horizon serve` answers the common dates from storage rather than
// recomputing them on every request (#19, P2-4; docs/05-projection-engine.md).
//
// # What is stored, and when it is stale
//
// The heat on each axis and the next action of every node with boundaries
// (#19, P2-4 and P2-5), at today, each
// offset in Options.Offsets, and each decision date its SSPs declare. Each
// answer is keyed by the digest of the documents it was computed from
// (view.DependencyDigest): the exports of the boundaries at or beneath the
// node, and of every boundary those inherit a control from. A stored answer is
// reused only while that digest is unchanged, so a changed assessment
// invalidates its boundary, its ancestors, and every boundary inheriting from
// it, and nothing else. Invalidation is computed, not traversed: there is no
// list of edges to keep in step with the engine.
//
// # What is not stored
//
// Who may see an answer. Answers are stored once per node, and the caller is
// checked on every request, exactly as the live view does, so the 404 rule is
// never cached. Any other date, a cell, a chain or an export is computed live.
//
// # The invariant
//
// A stored answer is byte-identical to the live one. TestStoredEqualsLive
// holds it for every persona, node and bucket.
package materialise

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/version"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// The kinds of answer stored: the heat on each axis, and the next action.
const (
	KindHeat       = "heat"
	KindHeatKSI    = "heat-ksi"
	KindNextAction = "next-action"
)

// heatKind is the kind a heat on an axis is stored as.
func heatKind(axis view.Axis) string {
	if axis == view.AxisKSI {
		return KindHeatKSI
	}
	return KindHeat
}

// kinds are the answers stored for every node: the heat on every axis the
// documents can draw, and the next action.
func kinds(v *view.View) []string {
	var out []string
	for _, axis := range view.Axes {
		if v.AxisAvailable(axis) == nil {
			out = append(out, heatKind(axis))
		}
	}
	return append(out, KindNextAction)
}

// Offsets are the default horizon buckets, in days from today. They are
// HORIZON_BUCKETS' default in docs/08 and the recompute audit's.
var Offsets = []int{0, 7, 14, 30}

// schemaVersion is bumped whenever what is stored changes shape. With the
// build's version and commit it makes the engine identity, so an answer
// computed by other code is a miss rather than a stale hit.
const schemaVersion = "materialise/2"

// Options configure a Materialiser.
type Options struct {
	// Offsets are the buckets in days from today; nil is Offsets.
	Offsets []int
	// Today is the projection's today, UTC midnight; nil is the clock's.
	Today func() time.Time
	// Engine overrides the engine identity, for tests.
	Engine string
	// Seq is the ledger entry the view's documents were read at, recorded
	// with each answer; 0 without a ledger.
	Seq int64
	// Log reports a store error. Answers fall back to live computation, so
	// an unreadable store slows serving but never changes an answer.
	Log func(format string, args ...any)
}

// Materialiser answers api.Source from stored answers where it can.
type Materialiser struct {
	mu    sync.RWMutex
	view  *view.View
	seq   int64
	store Store
	opts  Options
}

// New returns a Materialiser over v, storing in store.
func New(v *view.View, store Store, opts Options) *Materialiser {
	if opts.Offsets == nil {
		opts.Offsets = Offsets
	}
	if opts.Today == nil {
		opts.Today = func() time.Time {
			y, m, d := time.Now().UTC().Date()
			return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		}
	}
	if opts.Engine == "" {
		i := version.Read("horizon")
		opts.Engine = schemaVersion + " " + i.Version + "+" + i.Commit
	}
	if opts.Log == nil {
		opts.Log = func(string, ...any) {
			// No logger: a store failure is still answered live, just not reported.
		}
	}
	return &Materialiser{view: v, seq: opts.Seq, store: store, opts: opts}
}

// SetView replaces the documents answers are computed from, as read at ledger
// entry seq. Nothing is cleared: an answer whose inputs did not change is
// still a hit, and one whose inputs did is now a miss.
func (m *Materialiser) SetView(v *view.View, seq int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.view, m.seq = v, seq
}

func (m *Materialiser) current() (*view.View, int64) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.view, m.seq
}

// Buckets are the dates a node's answers are stored at: today plus each
// offset, and each decision date its SSPs declare, sorted, without repeats.
func (m *Materialiser) Buckets(node string) []time.Time {
	v, _ := m.current()
	return m.buckets(v, node)
}

func (m *Materialiser) buckets(v *view.View, node string) []time.Time {
	today := m.opts.Today()
	out := make([]time.Time, 0, len(m.opts.Offsets))
	for _, d := range m.opts.Offsets {
		out = append(out, today.AddDate(0, 0, d))
	}
	out = append(out, v.DecisionDates(node)...)
	slices.SortFunc(out, func(a, b time.Time) int { return a.Compare(b) })
	return slices.CompactFunc(out, time.Time.Equal)
}

func (m *Materialiser) isBucket(v *view.View, node string, at time.Time) bool {
	return slices.ContainsFunc(m.buckets(v, node), at.Equal)
}

// Report says what Warm did.
type Report struct {
	Nodes    int
	Answers  int
	Reused   int
	Computed int
	// Recomputed are the nodes with at least one answer computed rather
	// than reused, in tree order: after a document change, exactly the
	// nodes it invalidated.
	Recomputed []string
}

// Warm stores every node's answers at every bucket, computing only those
// whose inputs changed since they were stored.
func (m *Materialiser) Warm(ctx context.Context) (Report, error) {
	v, seq := m.current()
	var r Report
	answers := kinds(v)
	for _, node := range v.MaterialisableNodes() {
		if err := m.warmNode(ctx, v, seq, node, answers, &r); err != nil {
			return r, err
		}
	}
	return r, nil
}

// warmNode stores one node's answers at each of its buckets, counting them
// into r, and lists the node as recomputed if any answer was computed.
func (m *Materialiser) warmNode(ctx context.Context, v *view.View, seq int64, node string, answers []string, r *Report) error {
	r.Nodes++
	deps := v.DependencyDigest(node)
	computed := false
	for _, at := range m.buckets(v, node) {
		for _, kind := range answers {
			r.Answers++
			did, err := m.warmAnswer(ctx, v, seq, m.key(node, at, kind, deps), node, at, kind)
			if err != nil {
				return err
			}
			if did {
				r.Computed++
				computed = true
			} else {
				r.Reused++
			}
		}
	}
	if computed {
		r.Recomputed = append(r.Recomputed, node)
	}
	return nil
}

// warmAnswer stores one answer under k unless it is already stored. It
// reports whether the answer was computed.
func (m *Materialiser) warmAnswer(ctx context.Context, v *view.View, seq int64, k Key, node string, at time.Time, kind string) (bool, error) {
	if _, ok, err := m.store.Get(ctx, k); err != nil || ok {
		return false, err
	}
	body, err := compute(v, node, at, kind)
	if err != nil {
		return false, err
	}
	if err := m.store.Put(ctx, k, seq, body); err != nil {
		return false, err
	}
	return true, nil
}

// Rebuild throws every stored answer away and computes them all again.
func (m *Materialiser) Rebuild(ctx context.Context) (Report, error) {
	if err := m.store.Clear(ctx); err != nil {
		return Report{}, err
	}
	return m.Warm(ctx)
}

func (m *Materialiser) key(node string, at time.Time, kind, deps string) Key {
	return Key{Node: node, At: at.Format(view.DateLayout), Kind: kind, Deps: deps, Engine: m.opts.Engine}
}

// compute encodes a node's answer exactly as the API would send it.
func compute(v *view.View, node string, at time.Time, kind string) ([]byte, error) {
	var (
		a  any
		ok bool
	)
	switch kind {
	case KindHeat:
		a, ok = v.HeatOf(node, at, view.AxisNIST)
	case KindHeatKSI:
		a, ok = v.HeatOf(node, at, view.AxisKSI)
	case KindNextAction:
		a, ok = v.NextActionOf(node, at)
	default:
		return nil, fmt.Errorf("materialise: unknown kind %q", kind)
	}
	if !ok {
		return nil, fmt.Errorf("materialise: node %s has no %s", node, kind)
	}
	b, err := json.Marshal(a)
	if err != nil {
		return nil, fmt.Errorf("materialise: %w", err)
	}
	return b, nil
}

// stored returns a node's answer from the store, computing and storing it on
// a miss. ok is false when it fell back to nothing usable; the caller then
// answers live.
func stored[T any](m *Materialiser, v *view.View, seq int64, node string, at time.Time, kind string) (T, bool) {
	var out T
	ctx := context.Background()
	k := m.key(node, at, kind, v.DependencyDigest(node))
	body, ok, err := m.store.Get(ctx, k)
	if err != nil {
		m.opts.Log("materialise: reading %s %s %s: %v; answering live", node, k.At, kind, err)
		return out, false
	}
	if !ok {
		if body, err = compute(v, node, at, kind); err != nil {
			m.opts.Log("%v; answering live", err)
			return out, false
		}
		if err := m.store.Put(ctx, k, seq, body); err != nil {
			m.opts.Log("materialise: storing %s %s %s: %v", node, k.At, kind, err)
		}
	}
	if err := json.Unmarshal(body, &out); err != nil {
		m.opts.Log("materialise: decoding %s %s %s: %v; answering live", node, k.At, kind, err)
		return out, false
	}
	return out, true
}

// Heat answers from storage at a bucket, and live otherwise. The caller is
// checked first, every time: a stored answer carries no permission.
func (m *Materialiser) Heat(party, id string, at time.Time, axis view.Axis) (view.Heat, bool) {
	v, seq := m.current()
	if !v.Visible(party, id) || v.AxisAvailable(axis) != nil {
		return view.Heat{}, false
	}
	if m.isBucket(v, id, at) {
		if h, ok := stored[view.Heat](m, v, seq, id, at, heatKind(axis)); ok {
			return h, true
		}
	}
	return v.Heat(party, id, at, axis)
}

// AxisAvailable is the current documents'.
func (m *Materialiser) AxisAvailable(axis view.Axis) error {
	v, _ := m.current()
	return v.AxisAvailable(axis)
}

// NextAction: see Heat.
func (m *Materialiser) NextAction(party, id string, at time.Time) (view.NextAction, bool) {
	v, seq := m.current()
	if !v.Visible(party, id) {
		return view.NextAction{}, false
	}
	if m.isBucket(v, id, at) {
		if n, ok := stored[view.NextAction](m, v, seq, id, at, KindNextAction); ok {
			return n, true
		}
	}
	return v.NextAction(party, id, at)
}

// Subtree is live.
func (m *Materialiser) Subtree(party string) *tree.Node {
	v, _ := m.current()
	return v.Subtree(party)
}

// Cell is live.
func (m *Materialiser) Cell(party, id, col string, at time.Time, axis view.Axis) (view.CellDetail, bool) {
	v, _ := m.current()
	return v.Cell(party, id, col, at, axis)
}

// Chain is live.
func (m *Materialiser) Chain(party, requirement string) (view.Chain, bool) {
	v, _ := m.current()
	return v.Chain(party, requirement)
}

// Export is live.
func (m *Materialiser) Export(party, ref string) (view.Export, bool) {
	v, _ := m.current()
	return v.Export(party, ref)
}

// Document is live.
func (m *Materialiser) Document(party, href string) ([]byte, bool) {
	v, _ := m.current()
	return v.Document(party, href)
}
