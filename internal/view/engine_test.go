package view

import (
	"encoding/json"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/project"
)

// The engine's inputs, as table tests over the fixture federation with one
// thing changed at a time (#19, P2-1). Each case edits the OSCAL a producer
// would send, never Horizon's own structures, so what is tested is the join
// from documents to state.

const (
	arGrants       = "oscal/ar-bgm-grants.json"
	poamGrants     = "oscal/poam-bgm-grants.json"
	sspGrants      = "oscal/ssp-bgm-grants.json"
	arIdentity     = "oscal/ar-ods-identity.json"
	grantsBlocking = "7cf250f5-d148-5d30-bdba-1d2b90fc311a" // a blocks-ato risk on a failing finding
)

// fixtureFiles reads the fixture federation as bytes, keyed as LoadFS keys
// them.
func fixtureFiles(t *testing.T) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	root := os.DirFS("../../fixtures")
	err := fs.WalkDir(root, "oscal", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(root, p)
		files[p] = b
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// edit rewrites one document through a generic JSON tree.
func edit(t *testing.T, files map[string][]byte, path string, f func(doc map[string]any)) {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(files[path], &doc); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	f(doc)
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	files[path] = b
}

func viewOf(t *testing.T, files map[string][]byte) *View {
	t.Helper()
	v, err := New(LoadFiles(files), Options{})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// obj and arr walk a generic JSON tree, failing the test on a wrong shape.
func obj(t *testing.T, v any, key string) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)[key].(map[string]any)
	if !ok {
		t.Fatalf("no object %q", key)
	}
	return m
}

func arr(t *testing.T, v any, key string) []any {
	t.Helper()
	a, ok := v.(map[string]any)[key].([]any)
	if !ok {
		t.Fatalf("no array %q", key)
	}
	return a
}

// assessmentsOf is a boundary's assessments, found by its SSP's path.
func assessmentsOf(t *testing.T, v *View, sspPath string) []assessment {
	t.Helper()
	for _, b := range v.links.boundaries {
		if b.ssp.Path == sspPath {
			return v.assessed[b.id()]
		}
	}
	t.Fatalf("no boundary for %s", sspPath)
	return nil
}

func withRisk(t *testing.T, as []assessment, risk string) assessment {
	t.Helper()
	for _, a := range as {
		if a.risk == risk {
			return a
		}
	}
	t.Fatalf("no assessment carries risk %s", risk)
	return assessment{}
}

// A risk stops blocking only when it is closed or its deviation approved.
// Every other status, including one OSCAL does not define, still blocks: an
// unreadable status fails towards showing the risk.
func TestRiskStatusDecidesBlocking(t *testing.T) {
	cases := []struct {
		status string
		blocks bool
	}{
		{"open", true},
		{"investigating", true},
		{"remediating", true},
		{"deviation-requested", true},
		{"deviation-approved", false},
		{"closed", false},
		{"", true},
		{"not-an-oscal-status", true},
	}
	for _, c := range cases {
		t.Run(c.status, func(t *testing.T) {
			files := fixtureFiles(t)
			edit(t, files, arGrants, func(doc map[string]any) {
				for _, r := range arr(t, obj(t, doc, "assessment-results"), "results") {
					for _, rk := range r.(map[string]any)["risks"].([]any) {
						if rk.(map[string]any)["uuid"] == grantsBlocking {
							rk.(map[string]any)["status"] = c.status
						}
					}
				}
			})
			a := withRisk(t, assessmentsOf(t, viewOf(t, files), sspGrants), grantsBlocking)
			st := a.state(fixtureHorizon)
			if !st.Down {
				t.Fatal("the finding is not satisfied, so the control is down whatever the risk's status")
			}
			if st.Blocks != c.blocks {
				t.Errorf("status %q: blocks=%v, want %v", c.status, st.Blocks, c.blocks)
			}
		})
	}
}

// passingAssessment is a control on the boundary's own axis that passes now
// and whose evidence outlasts any horizon the milestone cases use.
func passingAssessment(t *testing.T, v *View) assessment {
	t.Helper()
	far := fixtureHorizon.AddDate(0, 3, 0)
	for _, a := range assessmentsOf(t, v, sspGrants) {
		if a.nist && !a.failing && a.expires != nil && a.expires.After(far) && len(a.provided) == 0 && a.observation != "" {
			return a
		}
	}
	t.Fatal("no passing assessment with long-lived evidence in the fixtures")
	return assessment{}
}

// addMilestone puts a new POA&M item on an observation, with one risk whose
// remediation carries the given tasks.
func addMilestone(t *testing.T, files map[string][]byte, observation, status, lifecycle string, tasks []any) {
	t.Helper()
	const risk, item = "0f8e1b52-3a4c-5d6e-8f70-81a2b3c4d5e6", "1a2b3c4d-5e6f-5a7b-8c9d-0e1f2a3b4c5d"
	edit(t, files, poamGrants, func(doc map[string]any) {
		p := obj(t, doc, "plan-of-action-and-milestones")
		risks, _ := p["risks"].([]any)
		p["risks"] = append(risks, map[string]any{
			"uuid": risk, "title": "Added by the test", "description": "Added by the test.", "statement": "Added by the test.",
			"status": status,
			"remediations": []any{map[string]any{
				"uuid": "2b3c4d5e-6f7a-5b8c-9d0e-1f2a3b4c5d6e", "lifecycle": lifecycle,
				"title": "Fix", "description": "Fix it.", "tasks": tasks,
			}},
		})
		p["poam-items"] = append(arr(t, doc["plan-of-action-and-milestones"], "poam-items"), map[string]any{
			"uuid": item, "title": "Added by the test", "description": "Added by the test.",
			"related-observations": []any{map[string]any{"observation-uuid": observation}},
			"related-risks":        []any{map[string]any{"risk-uuid": risk}},
		})
	})
}

func milestoneOn(date time.Time) map[string]any {
	return map[string]any{
		"uuid": "3c4d5e6f-7a8b-5c9d-8e1f-2a3b4c5d6e7f", "type": "milestone", "title": "Due",
		"timing": map[string]any{"on-date": map[string]any{"date": date.Format(time.RFC3339)}},
	}
}

// An open POA&M milestone that falls due before the horizon takes a passing
// control down. One that is closed, completed, or not a milestone does not.
func TestMilestonesProjectForward(t *testing.T) {
	before := fixtureHorizon.AddDate(0, 0, -5)
	soon := fixtureHorizon.AddDate(0, 0, 10)
	cases := []struct {
		name      string
		status    string
		lifecycle string
		tasks     []any
		down      bool
		open      bool // the milestone is still open, due or not
	}{
		{"open, due before the horizon", "open", "planned", []any{milestoneOn(before)}, true, true},
		{"open, due after the horizon", "open", "planned", []any{milestoneOn(soon)}, false, true},
		{"due exactly at the horizon", "open", "planned", []any{milestoneOn(fixtureHorizon)}, true, true},
		{"risk closed", "closed", "planned", []any{milestoneOn(before)}, false, false},
		{"deviation approved", "deviation-approved", "planned", []any{milestoneOn(before)}, false, false},
		{"remediation completed", "open", "completed", []any{milestoneOn(before)}, false, false},
		{"a task that is not a milestone", "open", "planned", []any{map[string]any{
			"uuid": "4d5e6f7a-8b9c-5d0e-9f2a-3b4c5d6e7f80", "type": "action", "title": "Do",
			"timing": map[string]any{"on-date": map[string]any{"date": before.Format(time.RFC3339)}},
		}}, false, false},
		{"a date range ending before the horizon", "open", "planned", []any{map[string]any{
			"uuid": "5e6f7a8b-9c0d-5e1f-8a3b-4c5d6e7f8091", "type": "milestone", "title": "Window",
			"timing": map[string]any{"within-date-range": map[string]any{
				"start": before.AddDate(0, 0, -30).Format(time.RFC3339), "end": before.Format(time.RFC3339),
			}},
		}}, true, true},
		{"a milestone nested under an action", "open", "planned", []any{map[string]any{
			"uuid": "6f7a8b9c-0d1e-5f2a-9b4c-5d6e7f8091a2", "type": "action", "title": "Do",
			"tasks": []any{milestoneOn(before)},
		}}, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := fixtureFiles(t)
			target := passingAssessment(t, viewOf(t, files))
			addMilestone(t, files, target.observation, c.status, c.lifecycle, c.tasks)
			v := viewOf(t, files)
			if len(v.Problems()) != 0 {
				t.Fatalf("the edit broke a join: %+v", v.Problems())
			}
			var got assessment
			for _, a := range assessmentsOf(t, v, sspGrants) {
				if a.observation == target.observation && a.controlID == target.controlID {
					got = a
				}
			}
			if st := got.state(fixtureHorizon); st.Down != c.down {
				t.Fatalf("down=%v, want %v (milestone %v)", st.Down, c.down, got.milestone)
			}
			if c.down && !strings.HasPrefix(reasonFor(got, fixtureHorizon), "POA&M milestone due ") {
				t.Errorf("reason %q does not name the milestone", reasonFor(got, fixtureHorizon))
			}
			if (got.milestone != nil) != c.open {
				t.Errorf("milestone %v kept=%v, want open=%v", got.milestone, got.milestone != nil, c.open)
			}
		})
	}
}

// A milestone inside the look-ahead window outlines the cell before it is
// due, the same way an expiry does.
func TestAMilestoneDueSoonMarksTheCellWorsening(t *testing.T) {
	far := fixtureHorizon.AddDate(1, 0, 0)
	soon := fixtureHorizon.AddDate(0, 0, worseningWindow-1)
	late := fixtureHorizon.AddDate(0, 0, worseningWindow+1)
	for name, c := range map[string]struct {
		milestone *time.Time
		worsening bool
	}{
		"none": {nil, false}, "inside the window": {&soon, true}, "past the window": {&late, false},
	} {
		_, cell := aggregate([]assessment{{family: "SI", nist: true, expires: &far, milestone: c.milestone}}, 1, fixtureHorizon)
		if cell.Worsening != c.worsening {
			t.Errorf("%s: worsening=%v, want %v", name, cell.Worsening, c.worsening)
		}
		if cell.State != string(project.StateNominal) {
			t.Errorf("%s: %s, want nominal before the milestone falls due", name, cell.State)
		}
	}
}

// An inherited control answers to its provider: the leveraging boundary's
// satisfied half and the provider's provided half must both be current. In
// the fixtures, Identity Services' ia-5 finding is not satisfied, so every
// boundary inheriting ia-5 from it is down on ia-5.
func TestInheritedControlsAnswerToTheirProvider(t *testing.T) {
	v := viewOf(t, fixtureFiles(t))
	var inherited []assessment
	for _, a := range assessmentsOf(t, v, sspGrants) {
		if normal(a.controlID) == "ia-5" && len(a.provided) > 0 {
			inherited = append(inherited, a)
		}
	}
	if len(inherited) == 0 {
		t.Fatal("no inherited ia-5 on Grants: the fixture join is not being read")
	}
	for _, a := range inherited {
		if len(a.providers) == 0 {
			t.Fatalf("%s on %s did not resolve to a provider", a.controlID, a.component)
		}
		own := project.StateAt(a.control(), fixtureHorizon)
		st := a.state(fixtureHorizon)
		if own.Down || !st.Down {
			t.Fatalf("own down=%v, projected down=%v: the case needs own passing and provider down", own.Down, st.Down)
		}
		if st.Blocks {
			t.Error("a provider's state took the leveraging boundary to blocks; blockers stay with the boundary that owns the risk")
		}
		if r := reasonFor(a, fixtureHorizon); r != "Inherited, and the provider's ia-5 is down at the 2026-10-15 horizon." {
			t.Errorf("reason %q", r)
		}
		if strings.Contains(reasonFor(a, fixtureHorizon), "Identity Services") {
			t.Error("the reason names the provider's boundary, which the caller may not be able to see")
		}
	}

	// Satisfy the provider's finding and the inherited control recovers.
	files := fixtureFiles(t)
	edit(t, files, arIdentity, func(doc map[string]any) {
		for _, r := range arr(t, obj(t, doc, "assessment-results"), "results") {
			for _, f := range r.(map[string]any)["findings"].([]any) {
				target := f.(map[string]any)["target"].(map[string]any)
				if strings.HasPrefix(target["target-id"].(string), "ia-5") {
					target["status"].(map[string]any)["state"] = "satisfied"
				}
			}
		}
	})
	for _, a := range assessmentsOf(t, viewOf(t, files), sspGrants) {
		if normal(a.controlID) == "ia-5" && len(a.provided) > 0 && a.state(fixtureHorizon).Down {
			t.Errorf("ia-5 on %s still down once the provider's finding is satisfied: %s", a.component, reasonFor(a, fixtureHorizon))
		}
	}
}

// An inherited statement that names a provided uuid no SSP exports is
// reported, and the control is judged on its own evidence rather than
// silently passing or failing.
func TestAnUnresolvedInheritanceIsReported(t *testing.T) {
	files := fixtureFiles(t)
	edit(t, files, sspGrants, func(doc map[string]any) {
		for _, ir := range arr(t, obj(t, obj(t, doc, "system-security-plan"), "control-implementation"), "implemented-requirements") {
			bcs, _ := ir.(map[string]any)["by-components"].([]any)
			for _, bc := range bcs {
				// Not every by-component inherits.
				ins, _ := bc.(map[string]any)["inherited"].([]any)
				for _, in := range ins {
					in.(map[string]any)["provided-uuid"] = "7a8b9c0d-1e2f-5a3b-8c5d-6e7f8091a2b3"
				}
			}
		}
	})
	v := viewOf(t, files)
	if !hasProblem(v, "which no SSP in the set exports") {
		t.Fatalf("no problem reported: %+v", v.Problems())
	}
	for _, a := range assessmentsOf(t, v, sspGrants) {
		if len(a.provided) > 0 && len(a.providers) != 0 {
			t.Errorf("%s resolved to a provider through a uuid nobody exports", a.controlID)
		}
	}
}

// Provider chains are followed, and a cycle in the documents terminates.
func TestInheritanceChainsAndCycles(t *testing.T) {
	far := fixtureHorizon.AddDate(1, 0, 0)
	leaf := &assessment{controlID: "ia-2", failing: true, blocksATO: true, expires: &far}
	mid := &assessment{controlID: "ia-2", expires: &far, providers: []*assessment{leaf}}
	top := assessment{controlID: "ia-2", expires: &far, providers: []*assessment{mid}}
	if st := top.state(fixtureHorizon); !st.Down || st.Blocks {
		t.Errorf("two hops from a failing, blocking provider: down=%v blocks=%v, want down and not blocking", st.Down, st.Blocks)
	}

	a := &assessment{controlID: "ia-5", expires: &far}
	b := &assessment{controlID: "ia-5", expires: &far, providers: []*assessment{a}}
	a.providers = []*assessment{b}
	if a.state(fixtureHorizon).Down {
		t.Error("a cycle of passing controls reads as down")
	}
	b.failing = true
	if !a.state(fixtureHorizon).Down {
		t.Error("a failing control inside a cycle is not seen")
	}
}

// Every cell names the documents and objects it was computed from, by the
// same digest the export lists, including what its controls inherit.
func TestCellsNameTheirEvidence(t *testing.T) {
	v := viewOf(t, fixtureFiles(t))
	var grants *boundary
	for _, b := range v.links.boundaries {
		if b.ssp.Path == sspGrants {
			grants = b
		}
	}
	node := grants.id()
	var party string
	for _, p := range v.Personas() {
		if p.NodeUUID == node {
			party = p.PartyUUID
		}
	}
	if party == "" {
		t.Fatal("no persona holds a role on Grants")
	}
	ev, ok := v.CellEvidence(party, node, "IA", fixtureHorizon)
	if !ok || len(ev) == 0 {
		t.Fatalf("IA cell on Grants has no evidence (ok=%v)", ok)
	}
	exported := map[string]string{}
	exp, _ := v.Export(party, node)
	for _, d := range exp.Documents {
		exported[strings.TrimPrefix(d.Href, "/")] = d.SHA256
	}
	kinds := map[string]bool{}
	var fromProvider bool
	for i, e := range ev {
		kinds[e.Kind] = true
		if i > 0 && !evidenceBefore(ev[i-1], e) {
			t.Errorf("evidence not sorted, or repeated, at %d: %+v after %+v", i, e, ev[i-1])
		}
		if want, ok := exported[e.Path]; ok && want != e.Document {
			t.Errorf("%s: evidence digest %s, export lists %s", e.Path, e.Document, want)
		}
		if e.Path == arIdentity {
			fromProvider = true
		}
		if len(e.Document) != 64 || e.UUID == "" {
			t.Errorf("incomplete evidence %+v", e)
		}
	}
	if !kinds["observation"] {
		t.Error("no observation named")
	}
	if !fromProvider {
		t.Error("the provider's assessment results are not named, although ia-5 is down because of them")
	}
	if _, ok := v.CellEvidence(party, node, "ZZ", fixtureHorizon); ok {
		t.Error("evidence for a column that is not drawn")
	}

	// A cell with a POA&M behind it names the item.
	var withPOAM bool
	for _, col := range []string{"AC", "AU", "CM", "CP", "IA", "IR", "PS", "RA", "SC", "SI"} {
		ev, _ := v.CellEvidence(party, node, col, fixtureHorizon)
		for _, e := range ev {
			withPOAM = withPOAM || e.Kind == "poam-item" && e.Path == poamGrants
		}
	}
	if !withPOAM {
		t.Error("no cell on Grants names a POA&M item, although its failing findings carry them")
	}
}

// evidenceBefore is CellEvidence's order, strictly: a repeat is not before
// itself.
func evidenceBefore(x, y project.Evidence) bool {
	if x.Path != y.Path {
		return x.Path < y.Path
	}
	if x.Kind != y.Kind {
		return x.Kind < y.Kind
	}
	return x.UUID < y.UUID
}
