package api_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// The axis parameter (#19, P2-5): 800-53 by default, KSI themes on request,
// 400 for an axis the contract does not name and 409 for one the documents
// cannot draw.
func TestTheAxisIsChosenAndRefused(t *testing.T) {
	v, h := fixtureServer(t)
	p, node := v.Personas()[0], ""
	for _, n := range v.MaterialisableNodes() {
		if v.Visible(p.PartyUUID, n) {
			node = n
			break
		}
	}
	ksi, ok := v.Heat(p.PartyUUID, node, fixtureToday, view.AxisKSI)
	if !ok || len(ksi.Columns) == 0 {
		t.Fatalf("premise: the fixtures draw a KSI heat with a column for %s (ok=%v)", p.ID, ok)
	}
	col := ksi.Columns[0]

	code, body := get(t, h, p.ID, "/v1/nodes/"+node+"/heat?horizon=2026-10-15&axis=ksi")
	var got view.Heat
	if code != 200 || json.Unmarshal([]byte(body), &got) != nil || got.Axis != "ksi" || got.Mapping == nil || got.Mapping.Title != view.KSICrosswalkTitle {
		t.Errorf("axis=ksi: %d %s", code, body)
	}
	code, body = get(t, h, p.ID, "/v1/nodes/"+node+"/heat?horizon=2026-10-15")
	if code != 200 || !strings.Contains(body, `"axis":"800-53"`) || strings.Contains(body, `"mapping"`) {
		t.Errorf("no axis is not the 800-53 axis: %d %s", code, body)
	}
	for _, c := range []struct {
		path string
		want int
	}{
		{"/v1/nodes/" + node + "/heat?axis=csf", 400},
		{"/v1/nodes/" + node + "/heat?axis=KSI", 400},
		{"/v1/nodes/" + node + "/cell?horizon=2026-10-15&axis=ksi&col=" + col, 200},
		{"/v1/nodes/" + node + "/cell?horizon=2026-10-15&col=" + col, 404},    // a KSI theme is no 800-53 family
		{"/v1/nodes/" + node + "/cell?axis=csf&col=" + col, 400},              // the axis is checked on cells too
		{"/v1/nodes/00000000-0000-5000-8000-000000000000/heat?axis=ksi", 404}, // the refusal rule still holds
	} {
		if code, body := get(t, h, p.ID, c.path); code != c.want {
			t.Errorf("%s: %d, want %d: %s", c.path, code, c.want, body)
		}
	}
	code, body = get(t, h, p.ID, "/v1/nodes/"+node+"/cell?horizon=2026-10-15&axis=ksi&col="+strings.ToLower(col))
	var cell view.CellDetail
	if code != 200 || json.Unmarshal([]byte(body), &cell) != nil || len(cell.Controls) == 0 || len(cell.Controls[0].Via) == 0 {
		t.Errorf("a KSI cell does not name its indicators: %d %s", code, body)
	}
}

func TestAnAxisTheDocumentsCannotDrawIsAConflict(t *testing.T) {
	files := map[string][]byte{}
	root := os.DirFS("../../fixtures")
	err := fs.WalkDir(root, "oscal", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), "mapping-") {
			return err
		}
		files[p], err = fs.ReadFile(root, p)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(view.LoadFiles(files), view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	h := (&api.Server{Source: v, Personas: v.Personas(), Horizon: fixtureToday}).Handler()
	p := v.Personas()[0]
	for _, path := range []string{
		"/v1/nodes/" + p.NodeUUID + "/heat?axis=ksi",
		"/v1/nodes/" + p.NodeUUID + "/cell?axis=ksi&col=IAM",
		"/v1/nodes/00000000-0000-5000-8000-000000000000/heat?axis=ksi",
	} {
		code, body := get(t, h, p.ID, path)
		if code != 409 || !strings.Contains(body, "axis_unavailable") || !strings.Contains(body, view.KSICrosswalkTitle) {
			t.Errorf("%s: %d, want 409 naming the crosswalk: %s", path, code, body)
		}
	}
	if code, _ := get(t, h, p.ID, "/v1/nodes/"+p.NodeUUID+"/heat"); code != 200 {
		t.Errorf("the 800-53 axis is refused without a crosswalk: %d", code)
	}
}
