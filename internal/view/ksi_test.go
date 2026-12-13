package view

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The KSI column axis (#19, P2-5): columns are FedRAMP 20x KSI themes, placed
// through SPARC's crosswalk from each indicator to 800-53 Rev 5. The
// crosswalks here are written in the shape SPARC's OscalMappingExportService
// exports (internal/sparc/testdata/sparc-ksi-crosswalk.json), with entries
// chosen for each test rather than FedRAMP's; the fixtures carry FedRAMP's.

const crosswalkPath = "oscal/mapping-fedramp-20x-ksi.json"

// entry is one crosswalk map: a KSI id, a target control id and the
// relationship ("" is SPARC's "intersects").
type entry struct{ ksi, control, relationship string }

// crosswalkDoc writes a mapping collection titled title. asArray writes
// `mappings` as the schema's array, which SPARC exports; otherwise as the
// single object go-oscal types it as.
func crosswalkDoc(t *testing.T, title string, asArray bool, entries ...entry) []byte {
	t.Helper()
	maps := make([]any, 0, len(entries))
	for _, e := range entries {
		rel := e.relationship
		if rel == "" {
			rel = "intersects"
		}
		maps = append(maps, map[string]any{
			"uuid":         "00000000-0000-4000-8000-000000000001",
			"relationship": rel,
			"sources":      []any{map[string]any{"type": "control", "id-ref": e.ksi}},
			"targets":      []any{map[string]any{"type": "control", "id-ref": e.control}},
		})
	}
	mapping := map[string]any{
		"uuid":            "3437f8ec-6e08-43e5-bedc-565efc001a54",
		"source-resource": map[string]any{"type": "catalog", "href": "#23b49131-f44e-426e-8ede-6caf87b190b1"},
		"target-resource": map[string]any{"type": "catalog", "href": "#58fa7cb1-ff7f-4c80-b52b-574294443e99"},
		"maps":            maps,
	}
	var mappings any = mapping
	if asArray {
		mappings = []any{mapping}
	}
	b, err := json.Marshal(map[string]any{"mapping-collection": map[string]any{
		"uuid": "51eb1536-8d94-4010-9eba-14f5836c4d36",
		"metadata": map[string]any{
			"title": title, "version": "2026.11.02.01", "oscal-version": "1.2.1",
			"last-modified": "2026-11-20T00:00:00Z",
		},
		"mappings": mappings,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// grantsCaller is the Grants boundary's node and a party holding a role on it.
func grantsCaller(t *testing.T, v *View) (node, party string) {
	t.Helper()
	for _, b := range v.links.boundaries {
		if b.ssp.Path == sspGrants {
			node = b.id()
		}
	}
	for _, p := range v.Personas() {
		if p.NodeUUID == node {
			party = p.PartyUUID
		}
	}
	if node == "" || party == "" {
		t.Fatal("no persona holds a role on Grants")
	}
	return node, party
}

func drawn(h Heat) []string {
	out := slices.Concat(h.Columns, h.Collapsed)
	slices.Sort(out)
	return out
}

func TestKSIAxisPlacesControlsByCrosswalk(t *testing.T) {
	files := fixtureFiles(t)
	files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, true,
		entry{ksi: "ksi-iam-aam", control: "ac-2"},
		entry{ksi: "ksi-svc-acm", control: "ac-2"},
		entry{ksi: "ksi-mla-ala", control: "au-6"},
		entry{ksi: "ksi-cna-dfp", control: "sc-7"},
		// Stated, but as no relationship: it places nothing.
		entry{ksi: "ksi-rpl-abo", control: "cp-9", relationship: "no-relationship"},
	)
	v := viewOf(t, files)
	node, party := grantsCaller(t, v)

	h, ok := v.Heat(party, node, fixtureHorizon, AxisKSI)
	if !ok {
		t.Fatal("no KSI heat for Grants")
	}
	if h.Axis != "ksi" {
		t.Errorf("axis %q, want ksi", h.Axis)
	}
	// ac-2 is under two themes; au-6.1 does not inherit au-6's, and cp-9's
	// no-relationship places it nowhere.
	if got, want := drawn(h), []string{"CNA", "IAM", "MLA", "SVC"}; !slices.Equal(got, want) {
		t.Errorf("columns %v, want %v", got, want)
	}

	as := assessmentsOf(t, v, sspGrants)
	placed := func(control string) []string {
		for i := range as {
			if as[i].nist && as[i].controlID == control {
				return v.columnsOf(AxisKSI, &as[i])
			}
		}
		t.Fatalf("Grants does not implement %s", control)
		return nil
	}
	for control, want := range map[string][]string{
		"ac-2": {"IAM", "SVC"}, "ac-2.1": nil, "au-6": {"MLA"}, "au-6.1": nil, "cp-9": nil, "sc-7": {"CNA"},
	} {
		if got := placed(control); !slices.Equal(got, want) {
			t.Errorf("%s placed under %v, want %v", control, got, want)
		}
	}

	// Off the axis: the nine NIST controls the crosswalk does not name, and
	// every control another authority issued.
	other := map[string]bool{}
	for _, a := range as {
		if !a.nist {
			other[normal(a.controlID)] = true
		}
	}
	if h.OffAxis == nil {
		t.Fatal("the KSI heat does not count what is off its axis")
	}
	if want := 9 + len(other); *h.OffAxis != want {
		t.Errorf("offAxis %d, want %d (9 unnamed NIST controls, %d from another authority)", *h.OffAxis, want, len(other))
	}
}

// Placement is the only difference between the axes. A crosswalk that puts
// every control under a theme spelt like its own family must draw the 800-53
// heat, cell for cell: the rollup is shared, not copied.
func TestKSICellsFollowThe80053Rules(t *testing.T) {
	files := fixtureFiles(t)
	v := viewOf(t, files)
	var entries []entry
	seen := map[string]bool{}
	for _, b := range v.links.boundaries {
		for _, a := range v.assessed[b.id()] {
			if a.nist && !seen[a.controlID] {
				seen[a.controlID] = true
				entries = append(entries, entry{ksi: "ksi-" + strings.ToLower(a.family) + "-x", control: a.controlID})
			}
		}
	}
	files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, true, entries...)
	v = viewOf(t, files)

	compared := 0
	for _, p := range v.Personas() {
		for _, node := range v.MaterialisableNodes() {
			nist, ok := v.Heat(p.PartyUUID, node, fixtureHorizon, AxisNIST)
			ksi, ok2 := v.Heat(p.PartyUUID, node, fixtureHorizon, AxisKSI)
			if ok != ok2 {
				t.Fatalf("%s %s: visible on one axis only", p.ID, node)
			}
			if !ok {
				continue
			}
			compared++
			if !reflect.DeepEqual(nist.Rows, ksi.Rows) || !slices.Equal(nist.Columns, ksi.Columns) || !slices.Equal(nist.Collapsed, ksi.Collapsed) {
				t.Errorf("%s %s: the axes disagree with the same placement\n800-53: %+v\nksi:    %+v", p.ID, node, nist, ksi)
			}
			for _, col := range nist.Columns {
				a, _ := v.Cell(p.PartyUUID, node, col, fixtureHorizon, AxisNIST)
				b, _ := v.Cell(p.PartyUUID, node, col, fixtureHorizon, AxisKSI)
				for i := range b.Controls {
					if len(b.Controls[i].Via) != 1 {
						t.Errorf("%s %s %s: via %v, want the one indicator", node, col, b.Controls[i].ControlID, b.Controls[i].Via)
					}
					b.Controls[i].Via = nil
				}
				if !reflect.DeepEqual(a, b) {
					t.Errorf("%s %s cell %s: the axes disagree\n800-53: %+v\nksi:    %+v", p.ID, node, col, a, b)
				}
			}
		}
	}
	if compared == 0 {
		t.Fatal("compared no heat")
	}
}

func TestTheKSIHeatNamesItsCrosswalk(t *testing.T) {
	files := fixtureFiles(t)
	files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, true, entry{ksi: "ksi-iam-aam", control: "ac-2"})
	v := viewOf(t, files)
	node, party := grantsCaller(t, v)
	h, _ := v.Heat(party, node, fixtureHorizon, AxisKSI)
	want := MappingRef{UUID: "51eb1536-8d94-4010-9eba-14f5836c4d36", Title: KSICrosswalkTitle, Version: "2026.11.02.01"}
	if h.Mapping == nil || *h.Mapping != want {
		t.Errorf("mapping %+v, want %+v", h.Mapping, want)
	}
	n, _ := v.Heat(party, node, fixtureHorizon, AxisNIST)
	if n.Mapping != nil || n.OffAxis != nil {
		t.Errorf("the 800-53 heat names a crosswalk or an off-axis count: %+v %v", n.Mapping, n.OffAxis)
	}
}

func TestAKSICellNamesTheIndicatorsBehindEachControl(t *testing.T) {
	files := fixtureFiles(t)
	var entries []entry
	for _, c := range []string{"ac-2", "ac-2.1", "ia-2", "ia-5", "au-6", "au-6.1", "cp-4", "cp-9", "sc-7", "sc-28", "si-4", "si-7"} {
		entries = append(entries, entry{ksi: "ksi-iam-zzz", control: c}, entry{ksi: "ksi-iam-aam", control: c})
	}
	entries = append(entries, entry{ksi: "ksi-iam-aam", control: "ac-2"}) // a repeat is one indicator
	files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, true, entries...)
	v := viewOf(t, files)
	node, party := grantsCaller(t, v)
	c, ok := v.Cell(party, node, "IAM", fixtureHorizon, AxisKSI)
	if !ok || len(c.Controls) == 0 {
		t.Fatalf("no IAM cell on Grants (ok=%v)", ok)
	}
	for _, ctl := range c.Controls {
		if want := []string{"ksi-iam-aam", "ksi-iam-zzz"}; !slices.Equal(ctl.Via, want) {
			t.Errorf("%s via %v, want %v", ctl.ControlID, ctl.Via, want)
		}
	}
	if _, ok := v.Cell(party, node, "AC", fixtureHorizon, AxisKSI); ok {
		t.Error("an 800-53 family answered as a KSI column")
	}
}

func TestTheKSIAxisNeedsExactlyOneCrosswalk(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		files := fixtureFiles(t)
		files[crosswalkPath] = crosswalkDoc(t, "FedRAMP Rev 4 to Rev 5", true, entry{ksi: "ksi-iam-aam", control: "ac-2"})
		v := viewOf(t, files)
		if err := v.AxisAvailable(AxisKSI); !errors.Is(err, ErrNoCrosswalk) {
			t.Errorf("a set with no KSI crosswalk offers the KSI axis: %v", err)
		}
		if err := v.AxisAvailable(AxisNIST); err != nil {
			t.Errorf("the 800-53 axis is refused: %v", err)
		}
		node, party := grantsCaller(t, v)
		if _, ok := v.Heat(party, node, fixtureHorizon, AxisKSI); ok {
			t.Error("a KSI heat with no crosswalk")
		}
	})
	t.Run("two", func(t *testing.T) {
		files := fixtureFiles(t)
		files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, true, entry{ksi: "ksi-iam-aam", control: "ac-2"})
		files["oscal/mapping-fedramp-20x-ksi-copy.json"] = crosswalkDoc(t, KSICrosswalkTitle, false, entry{ksi: "ksi-svc-acm", control: "ac-2"})
		v := viewOf(t, files)
		err := v.AxisAvailable(AxisKSI)
		if !errors.Is(err, ErrNoCrosswalk) || !strings.Contains(err.Error(), "2 mapping collections") {
			t.Errorf("two crosswalks offer the KSI axis, or do not say why not: %v", err)
		}
		reported := 0
		for _, p := range v.Problems() {
			if strings.HasPrefix(p.Path, "oscal/mapping-fedramp-20x-ksi") && strings.Contains(p.Detail, "the KSI axis is refused") {
				reported++
			}
		}
		if reported != 2 {
			t.Errorf("the ambiguity is reported on %d documents, want both", reported)
		}
		for _, d := range v.Dependencies(v.MaterialisableNodes()[0]) {
			if d.Model == modelMapping {
				t.Errorf("an ambiguous crosswalk %s is a dependency", d.Path)
			}
		}
	})
}

func TestTheCrosswalkDecodes(t *testing.T) {
	for _, asArray := range []bool{true, false} {
		files := fixtureFiles(t)
		files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, asArray,
			entry{ksi: "KSI-IAM-AAM", control: "AC-2"}, // SPARC writes canonical ids; case is not trusted
			entry{ksi: "not-a-ksi", control: "ac-2.1"},
		)
		v := viewOf(t, files)
		if err := v.AxisAvailable(AxisKSI); err != nil {
			t.Fatalf("array=%v: %v", asArray, err)
		}
		node, party := grantsCaller(t, v)
		h, _ := v.Heat(party, node, fixtureHorizon, AxisKSI)
		if got := drawn(h); !slices.Equal(got, []string{"IAM"}) {
			t.Errorf("array=%v: columns %v, want [IAM]", asArray, got)
		}
		if !hasProblem(v, "not-a-ksi") {
			t.Errorf("array=%v: a source that is not a KSI id is not reported", asArray)
		}
	}
}

// The crosswalk is an input to every answer on either axis: it is exported
// with every boundary, so the recompute audit downloads it, and it is in every
// node's dependencies, so a changed crosswalk is a cache miss.
func TestTheCrosswalkIsExportedAndADependency(t *testing.T) {
	files := fixtureFiles(t)
	base := viewOf(t, files).DependencyDigest(viewOf(t, files).MaterialisableNodes()[0])
	files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, true, entry{ksi: "ksi-iam-aam", control: "ac-2"})
	v := viewOf(t, files)
	node, party := grantsCaller(t, v)
	e, _ := v.Export(party, node)
	var listed bool
	for _, d := range e.Documents {
		listed = listed || d.Model == modelMapping && d.Href == "/oscal/mapping-fedramp-20x-ksi.json"
	}
	if !listed {
		t.Errorf("the export does not list the crosswalk: %+v", e.Documents)
	}
	if _, ok := v.Document(party, "/oscal/mapping-fedramp-20x-ksi.json"); !ok {
		t.Error("the exported crosswalk does not resolve")
	}
	with := v.DependencyDigest(v.MaterialisableNodes()[0])
	files[crosswalkPath] = crosswalkDoc(t, KSICrosswalkTitle, true, entry{ksi: "ksi-svc-acm", control: "ac-2"})
	changed := viewOf(t, files).DependencyDigest(v.MaterialisableNodes()[0])
	if base == with || with == changed {
		t.Errorf("the crosswalk does not move the dependency digest: %s %s %s", base, with, changed)
	}
}

func TestParseAxis(t *testing.T) {
	for in, want := range map[string]Axis{"": AxisNIST, "800-53": AxisNIST, "ksi": AxisKSI} {
		if got, err := ParseAxis(in); err != nil || got != want {
			t.Errorf("ParseAxis(%q) = %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"KSI", "csf", "800-53r5"} {
		if _, err := ParseAxis(bad); err == nil {
			t.Errorf("ParseAxis(%q) accepted", bad)
		}
	}
}
