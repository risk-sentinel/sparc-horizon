package fixtures

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	"github.com/risk-sentinel/sparc-horizon/internal/keys"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// scale is the scale set, generated and loaded once for the package's tests,
// which only read it: generating 10,450 responses under -race is the cost of
// this file.
var scale struct {
	once sync.Once
	tree Tree
	set  *view.Set
	view *view.View
	err  error
}

// scaleView generates the scale shape and loads it the way the engine does.
func scaleView(t *testing.T) (Tree, *view.Set, *view.View) {
	t.Helper()
	scale.once.Do(func() {
		scale.tree, scale.err = NewWithShape(keys.Namespace(), ScaleShape()).OSCAL()
		if scale.err != nil {
			return
		}
		scale.set = view.LoadFiles(scale.tree)
		scale.view, scale.err = view.New(scale.set, view.Options{})
	})
	if scale.err != nil {
		t.Fatal(scale.err)
	}
	return scale.tree, scale.set, scale.view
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
		h, ok := v.HeatOf(node, BaseDate.AddDate(0, 0, d), view.AxisNIST)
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

// A cell is worsening when evidence expires soon or a milestone falls due soon,
// so the count above cannot tell the two apart. The drill-down's reasons can:
// each cause must put controls down on its own somewhere in the scale
// boundary, or the gate times a set that never exercises it.
func TestScaleBoundaryDownForEachCause(t *testing.T) {
	_, _, v := scaleView(t)
	node := findNode(v.Tree().Root, ScaleBoundaryName)
	expired, milestone := 0, 0
	for _, p := range v.Personas() {
		if p.NodeUUID == node {
			expired, milestone = downCauses(t, v, p.PartyUUID, node)
			break
		}
	}
	t.Logf("down for expired evidence %d, for an open milestone %d", expired, milestone)
	if expired == 0 {
		t.Error("no control in the scale boundary is down because its evidence expired")
	}
	if milestone == 0 {
		t.Error("no control in the scale boundary is down because a POA&M milestone is still open")
	}
}

// downCauses counts, across the horizons the engine tests use, the controls
// under a node down because their evidence expired and those down because a
// POA&M milestone is past its date and still open, read from the drill-down's
// reasons as a caller sees them.
func downCauses(t *testing.T, v *view.View, party, node string) (expired, milestone int) {
	t.Helper()
	for _, d := range []int{0, 14, 30, 90} {
		at := BaseDate.AddDate(0, 0, d)
		h, ok := v.Heat(party, node, at, view.AxisNIST)
		if !ok {
			t.Fatalf("no heat for %s at +%d", node, d)
		}
		for _, col := range h.Columns {
			cell, ok := v.Cell(party, node, col, at, view.AxisNIST)
			if !ok {
				continue
			}
			for _, c := range cell.Controls {
				switch {
				case strings.HasPrefix(c.Reason, "Evidence expires "):
					expired++
				case strings.HasPrefix(c.Reason, "POA&M milestone due "):
					milestone++
				}
			}
		}
	}
	return expired, milestone
}

// The committed fixtures exercise the same rule: summed over the boundaries,
// some control is down for expired evidence and some for a milestone past its
// date on an item fixed but not yet closed out.
func TestFixturesDownForEachCause(t *testing.T) {
	tr, err := New(keys.Namespace()).OSCAL()
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(view.LoadFiles(tr), view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	expired, milestone := 0, 0
	for _, p := range v.Personas() {
		if p.NodeType != string(tree.Boundary) {
			continue
		}
		e, m := downCauses(t, v, p.PartyUUID, p.NodeUUID)
		expired += e
		milestone += m
	}
	t.Logf("down for expired evidence %d, for an open milestone %d", expired, milestone)
	if expired == 0 || milestone == 0 {
		t.Errorf("expired %d, milestone %d: the fixtures must exercise both", expired, milestone)
	}
}

func TestScaleSetIsDeterministic(t *testing.T) {
	a, _, _ := scaleView(t)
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
