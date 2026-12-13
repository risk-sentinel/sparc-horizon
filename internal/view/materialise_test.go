package view

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

// What internal/materialise relies on, checked in the package that provides
// it.
func TestTheMaterialiserInputs(t *testing.T) {
	v := load(t, "../../fixtures", Options{})
	nodes := v.MaterialisableNodes()
	if len(nodes) != 11 {
		t.Fatalf("%d materialisable nodes, want 11 (4 organizations, 7 boundaries)", len(nodes))
	}
	at := time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)
	for _, node := range nodes {
		// The unchecked answers are the checked ones, for anyone who may see.
		for _, p := range v.Personas() {
			if !v.Visible(p.PartyUUID, node) {
				continue
			}
			h, _ := v.Heat(p.PartyUUID, node, at, AxisNIST)
			hu, ok := v.HeatOf(node, at, AxisNIST)
			n, _ := v.NextAction(p.PartyUUID, node, at)
			nu, nok := v.NextActionOf(node, at)
			a, _ := json.Marshal([]any{h, n})
			b, _ := json.Marshal([]any{hu, nu})
			if !ok || !nok || string(a) != string(b) {
				t.Fatalf("%s: the unchecked answer differs from the checked one", node)
			}
		}
		if v.DependencyDigest(node) == "" || len(v.Dependencies(node)) == 0 {
			t.Fatalf("%s has no dependencies", node)
		}
		dates := v.DecisionDates(node)
		if !slices.IsSortedFunc(dates, func(a, b time.Time) int { return a.Compare(b) }) {
			t.Errorf("%s: decision dates unsorted: %v", node, dates)
		}
	}
	for _, id := range []string{"no-such-node"} {
		if v.Dependencies(id) != nil || v.DependencyDigest(id) != "" || v.DecisionDates(id) != nil {
			t.Error("an unknown node has dependencies or dates")
		}
		if _, ok := v.HeatOf(id, at, AxisNIST); ok {
			t.Error("an unknown node has a heat")
		}
		if _, ok := v.NextActionOf(id, at); ok {
			t.Error("an unknown node has a next action")
		}
	}
}
