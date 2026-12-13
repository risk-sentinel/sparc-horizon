package view

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
)

// What internal/materialise needs from a view (#19, P2-4): which nodes have
// answers to store, which dates to store them at, what each node's answers
// are computed from, and the answers themselves without a caller.

// decisionDateProp is the namespace prop an SSP's next decision date is in,
// matched under the same namespace prefix the recompute audit uses
// (internal/audit), so the two agree on the dates.
const (
	decisionDateProp = "next-decision-date"
	nsPrefix         = "https://sparc.risk-sentinel.org/ns"
)

// MaterialisableNodes is every node with a heat to draw (an organization or a
// boundary with at least one boundary beneath or at it), in tree order.
func (v *View) MaterialisableNodes() []string {
	var out []string
	var walk func(n *tree.Node)
	walk = func(n *tree.Node) {
		if len(v.boundariesUnder(n)) > 0 {
			out = append(out, n.ID)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	if v.tree.Root != nil {
		walk(v.tree.Root)
	}
	return out
}

// DecisionDates are the `next-decision-date`s the SSPs of the boundaries at
// or beneath node declare, sorted and without repeats.
func (v *View) DecisionDates(node string) []time.Time {
	n, ok := v.nodes[node]
	if !ok {
		return nil
	}
	seen := map[time.Time]bool{}
	for _, b := range v.boundariesUnder(n) {
		for _, p := range deref(b.plan.Metadata.Props) {
			if p.Name != decisionDateProp || !strings.HasPrefix(p.Ns, nsPrefix) {
				continue
			}
			if t, err := time.Parse(DateLayout, p.Value); err == nil {
				seen[t] = true
			}
		}
	}
	out := make([]time.Time, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out
}

// Dependencies are the documents a node's answers are computed from: the
// exports of the boundaries at or beneath it, and of every boundary those
// inherit a control from, followed to maxInheritance. It is the same set the
// recompute audit downloads (P2-2), so a stored answer whose dependencies are
// unchanged is one the audit would recompute identically.
func (v *View) Dependencies(node string) []*Document {
	n, ok := v.nodes[node]
	if !ok {
		return nil
	}
	seen := map[*boundary]bool{}
	var visit func(b *boundary, depth int)
	visit = func(b *boundary, depth int) {
		if seen[b] || depth > maxInheritance {
			return
		}
		seen[b] = true
		for _, a := range v.assessed[b.id()] {
			for _, p := range a.providers {
				visit(p.boundary, depth+1)
			}
		}
	}
	for _, b := range v.boundariesUnder(n) {
		visit(b, 0)
	}
	docs := map[*Document]bool{}
	for b := range seen {
		for _, d := range v.exportDocs(b) {
			docs[d] = true
		}
	}
	out := make([]*Document, 0, len(docs))
	for d := range docs {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// DependencyDigest is the hex SHA-256 over a node's dependencies, one
// "<path> <sha256>" line each, sorted by path: equal digests mean every input
// is byte-identical, so the stored answer still stands. Empty for an unknown
// node.
func (v *View) DependencyDigest(node string) string {
	deps := v.Dependencies(node)
	if deps == nil {
		return ""
	}
	h := sha256.New()
	for _, d := range deps {
		_, _ = h.Write([]byte(d.Path + " " + d.SHA256() + "\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Visible reports whether party may see node.
func (v *View) Visible(party, node string) bool { return v.visible(party, node) }

// HeatOf and NextActionOf compute a node's answers with NO authorization
// check. They exist for internal/materialise, which stores answers once per
// node and checks the caller when it serves one; nothing that answers a
// request may call them. api.Source does not include them, so a handler
// cannot.
func (v *View) HeatOf(node string, at time.Time, axis Axis) (Heat, bool) {
	n, bs, ok := v.unchecked(node)
	if !ok || v.AxisAvailable(axis) != nil {
		return Heat{}, false
	}
	return v.heatOf(n, bs, node, at, axis), true
}

// NextActionOf: see HeatOf.
func (v *View) NextActionOf(node string, at time.Time) (NextAction, bool) {
	_, bs, ok := v.unchecked(node)
	if !ok {
		return NextAction{}, false
	}
	return v.nextActionOf(bs, node, at), true
}

func (v *View) unchecked(id string) (*tree.Node, []*boundary, bool) {
	n, ok := v.nodes[id]
	if !ok {
		return nil, nil, false
	}
	bs := v.boundariesUnder(n)
	return n, bs, len(bs) > 0
}
