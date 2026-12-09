package fixtures

import (
	"bytes"
	"testing"

	"github.com/risk-sentinel/sparc-horizon/internal/keys"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// scaleView generates the scale shape and loads it the way the engine does.
func scaleView(t *testing.T) (Tree, *view.Set, *view.View) {
	t.Helper()
	tree, err := NewWithShape(keys.Namespace(), ScaleShape()).OSCAL()
	if err != nil {
		t.Fatal(err)
	}
	set := view.LoadFiles(tree)
	v, err := view.New(set, view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return tree, set, v
}

// The owner's measure of a boundary's size is its control responses: each
// control answered at the system level, and again by every component
// responsible for it (#19, 2026-12-09). The counts are read from the documents
// as the engine loaded them, not from the shape's own tables, so a builder
// that dropped responses would fail here rather than pass a smaller gate.
func TestScaleBoundaryHoldsTenThousandControlResponses(t *testing.T) {
	_, set, v := scaleView(t)
	if len(set.Problems) != 0 {
		t.Fatalf("the scale set loads with %d problems, first %+v", len(set.Problems), set.Problems[0])
	}

	var ssp *view.Document
	for _, d := range set.Docs {
		if d.Doc.SystemSecurityPlan != nil && d.Doc.SystemSecurityPlan.SystemCharacteristics.SystemNameShort == ScaleBoundaryShort {
			ssp = d
		}
	}
	if ssp == nil {
		t.Fatal("no SSP for the scale boundary")
	}
	plan := ssp.Doc.SystemSecurityPlan
	parts, responses, systemLevel := 0, 0, 0
	thisSystem := map[string]bool{}
	for _, c := range plan.SystemImplementation.Components {
		if c.Type == thisSystemSlug {
			thisSystem[c.UUID] = true
		}
	}
	components := map[string]bool{}
	for _, ir := range plan.ControlImplementation.ImplementedRequirements {
		parts++
		for _, bc := range deref(ir.ByComponents) {
			responses++
			components[bc.ComponentUuid] = true
			if thisSystem[bc.ComponentUuid] {
				systemLevel++
			}
		}
	}
	inventoried := len(deref(plan.SystemImplementation.InventoryItems))
	t.Logf("scale boundary: %d control parts, %d responses (%d system level), %d inventoried components", parts, responses, systemLevel, inventoried)
	if parts != 650 {
		t.Errorf("%d control parts, want a Moderate boundary's 650", parts)
	}
	if responses < 10_000 {
		t.Errorf("%d control responses, want at least 10,000", responses)
	}
	if systemLevel != parts {
		t.Errorf("%d system-level responses for %d parts: every part is answered at the system level", systemLevel, parts)
	}
	if inventoried < 600 || inventoried > 800 {
		t.Errorf("%d inventoried components, want a small production boundary's 600-800", inventoried)
	}

	// Every response is assessed: the engine's work scales with the 10,000,
	// not with the 650.
	assessed := 0
	for _, c := range v.Chains() {
		if components[c.Component] && c.Observation != "" {
			assessed++
		}
	}
	if assessed < responses {
		t.Errorf("%d of %d responses carry an assessed observation", assessed, responses)
	}
}

// A large federation that is uniformly green would measure the cheap path. The
// scale boundary carries the fixture mix: every cell state, inherited cells,
// blockers, and observations that expire inside the horizon.
func TestScaleBoundaryExercisesTheEngine(t *testing.T) {
	_, _, v := scaleView(t)
	node := findNode(v.Tree().Root, ScaleBoundaryName)
	if node == "" {
		t.Fatal("no node for the scale boundary")
	}
	states := map[string]int{}
	inherited, blockers, worsening := 0, 0, 0
	for _, d := range []int{0, 14, 30, 90} {
		h, ok := v.HeatOf(node, BaseDate.AddDate(0, 0, d))
		if !ok {
			t.Fatalf("no heat for the scale boundary at +%d", d)
		}
		for _, r := range h.Rows {
			for _, c := range r.Cells {
				states[c.State]++
				if c.Inherited {
					inherited++
				}
				blockers += c.Blockers
				if c.Worsening {
					worsening++
				}
			}
		}
	}
	t.Logf("cell states %v, inherited %d, blockers %d, worsening %d", states, inherited, blockers, worsening)
	for _, s := range []string{"nominal", "watch", "degraded", "blocks"} {
		if states[s] == 0 {
			t.Errorf("no %s cell in the scale boundary's heat", s)
		}
	}
	if inherited == 0 || blockers == 0 || worsening == 0 {
		t.Errorf("inherited %d, blockers %d, worsening %d: each must appear", inherited, blockers, worsening)
	}
}

func TestScaleSetIsDeterministic(t *testing.T) {
	a, err := NewWithShape(keys.Namespace(), ScaleShape()).OSCAL()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewWithShape(keys.Namespace(), ScaleShape()).OSCAL()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len(b) {
		t.Fatalf("%d files, then %d", len(a), len(b))
	}
	for p, want := range a {
		if !bytes.Equal(b[p], want) {
			t.Errorf("%s differs between two generations", p)
		}
	}
}

func findNode(n *tree.Node, name string) string {
	if n == nil {
		return ""
	}
	if n.Name == name && n.NodeType == tree.Boundary {
		return n.ID
	}
	for _, c := range n.Children {
		if id := findNode(c, name); id != "" {
			return id
		}
	}
	return ""
}

func deref[T any](p *[]T) []T {
	if p == nil {
		return nil
	}
	return *p
}
