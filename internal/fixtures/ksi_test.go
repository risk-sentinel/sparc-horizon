package fixtures

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/keys"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// coverage draws every node's heat on an axis at +0, +14, +30 and +90 days,
// and returns how many cells were in each state and the fewest controls any
// KSI heat counted off the axis.
func coverage(t *testing.T, v *view.View, axis view.Axis) (map[string]int, int) {
	t.Helper()
	states, fewestOff := map[string]int{}, -1
	for _, node := range v.MaterialisableNodes() {
		for _, d := range []int{0, 14, 30, 90} {
			h, ok := v.HeatOf(node, BaseDate.AddDate(0, 0, d), axis)
			if !ok {
				t.Fatalf("no %s heat for %s at +%d", axis, node, d)
			}
			if axis == view.AxisKSI {
				if h.Mapping == nil || h.Mapping.Title != view.KSICrosswalkTitle || h.OffAxis == nil {
					t.Fatalf("%s: the KSI heat does not name its crosswalk or count what is off it: %+v", node, h)
				}
				if fewestOff < 0 || *h.OffAxis < fewestOff {
					fewestOff = *h.OffAxis
				}
			}
			for _, r := range h.Rows {
				for _, c := range r.Cells {
					states[c.State]++
				}
			}
		}
	}
	return states, fewestOff
}

func checkKSICoverage(t *testing.T, name string, v *view.View, want []string) {
	t.Helper()
	states, fewestOff := coverage(t, v, view.AxisKSI)
	t.Logf("%s: KSI cell states %v, fewest off the axis %d", name, states, fewestOff)
	for _, s := range want {
		if states[s] == 0 {
			t.Errorf("%s: no %s cell on the KSI axis", name, s)
		}
	}
	if fewestOff < 1 {
		t.Errorf("%s: a KSI heat with nothing off its axis, so the count is never exercised", name)
	}
}

// The committed fixtures draw, on the KSI axis through FedRAMP's own
// crosswalk, every state their 800-53 axis draws. They have never had a
// watch cell on either axis: a watch needs a pass ratio from 0.85 to 0.95,
// so at least seven controls in one cell, and no fixture cell holds that
// many. Every KSI heat has controls the crosswalk places nowhere.
func TestFixturesExerciseTheKSIAxis(t *testing.T) {
	tr, err := New(keys.Namespace()).OSCAL()
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(view.LoadFiles(tr), view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	nist, _ := coverage(t, v, view.AxisNIST)
	var want []string
	for s := range nist {
		want = append(want, s)
	}
	slices.Sort(want)
	if len(want) < 3 {
		t.Fatalf("premise: the 800-53 axis draws only %v", want)
	}
	checkKSICoverage(t, "fixtures", v, want)
}

// The scale set draws all four states on the KSI axis, the boundary and the
// organization above it together, as on the 800-53 axis.
func TestScaleSetExercisesTheKSIAxis(t *testing.T) {
	_, _, v := scaleView(t)
	checkKSICoverage(t, "scale", v, []string{"nominal", "watch", "degraded", "blocks"})
}

// The crosswalk is FedRAMP's, copied with its provenance: the release SPARC
// vendors, every indicator id in SPARC's canonical form, and the four entries
// internal/sparc's fixture took from SPARC's own export among them.
func TestTheCrosswalkIsFedRAMPs(t *testing.T) {
	src, err := readKSICrosswalk()
	if err != nil {
		t.Fatal(err)
	}
	if src.ReleaseTag != "2026.11.02.01" || src.SourceCommit != "64fa769510416fa75fd00a4689466094265b8083" ||
		src.SHA256 != "782faecae3eee4aa2aa9d32cdb0de4c929524f2e41dc1f3d143a94a9ca64c4e3" {
		t.Errorf("provenance %s %s %s is not the release SPARC vendors", src.ReleaseTag, src.SourceCommit, src.SHA256)
	}
	seen := map[[2]string]bool{}
	for _, e := range src.Entries {
		k := [2]string{e.KSI, e.Control}
		if seen[k] {
			t.Errorf("entry %v repeats", k)
		}
		seen[k] = true
	}
	if len(src.Entries) != 558 {
		t.Errorf("%d entries, want FedRAMP's 558", len(src.Entries))
	}

	b, err := os.ReadFile("../sparc/testdata/sparc-ksi-crosswalk.json")
	if err != nil {
		t.Fatal(err)
	}
	var exported struct {
		MappingCollection struct {
			Metadata struct {
				Title   string `json:"title"`
				Version string `json:"version"`
			} `json:"metadata"`
			Mappings []struct {
				Maps []struct {
					Sources []struct {
						IDRef string `json:"id-ref"`
					} `json:"sources"`
					Targets []struct {
						IDRef string `json:"id-ref"`
					} `json:"targets"`
				} `json:"maps"`
			} `json:"mappings"`
		} `json:"mapping-collection"`
	}
	if err := json.Unmarshal(b, &exported); err != nil {
		t.Fatal(err)
	}
	mc := exported.MappingCollection
	if mc.Metadata.Title != view.KSICrosswalkTitle || mc.Metadata.Version != src.ReleaseTag {
		t.Errorf("SPARC's export is %q %q", mc.Metadata.Title, mc.Metadata.Version)
	}
	for _, m := range mc.Mappings[0].Maps {
		k := [2]string{m.Sources[0].IDRef, m.Targets[0].IDRef}
		if !seen[k] {
			t.Errorf("SPARC exports %v, which the fixtures' crosswalk does not carry", k)
		}
	}
}

// The committed crosswalk is the one the KSI axis selects, and carries every
// entry, so the fixtures are drawn through all of it.
func TestTheCommittedCrosswalkIsTheAxisCrosswalk(t *testing.T) {
	tr, err := New(keys.Namespace()).OSCAL()
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(view.LoadFiles(Tree{pathKSICrosswalk: tr[pathKSICrosswalk], pathSSP(Boundaries[0]): tr[pathSSP(Boundaries[0])]}), view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.AxisAvailable(view.AxisKSI); err != nil {
		t.Fatalf("the committed crosswalk is not selected: %v", err)
	}
	for _, p := range v.Problems() {
		if p.Path == pathKSICrosswalk {
			t.Errorf("the crosswalk reports a problem: %+v", p)
		}
	}
	var doc mappingCollectionDoc
	if err := json.Unmarshal(tr[pathKSICrosswalk], &doc); err != nil {
		t.Fatal(err)
	}
	src, _ := readKSICrosswalk()
	if n := len(doc.MappingCollection.Mappings[0].Maps); n != len(src.Entries) {
		t.Errorf("the document carries %d maps, want %d", n, len(src.Entries))
	}
	if got := doc.MappingCollection.Metadata.LastModified; !got.Equal(BaseDate) || got.Location() != time.UTC {
		t.Errorf("last-modified %v, want the base date", got)
	}
	if !slices.ContainsFunc(doc.MappingCollection.Mappings[0].Maps, func(m mappingMap) bool {
		return m.Relationship != "intersects"
	}) {
		return
	}
	t.Error("a map is not `intersects`, which is the only relationship SPARC's import writes")
}
