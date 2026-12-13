package sparc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/keys"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// nistAsSPARC serves NIST's example chain the way SPARC serves documents: the
// SSP carries SPARC's `node-type: system` and `parent-uuid`, every document is
// behind the list and export routes, over TLS, with a Bearer token. SPARC's
// KSI crosswalk is served beside them, as SPARC serves its mappings.
func nistAsSPARC(t *testing.T, boundary string) *fakeSPARC {
	t.Helper()
	nist := os.DirFS("../oscal/testdata/nist")
	read := func(name string) string {
		b, err := fs.ReadFile(nist, name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var ssp map[string]map[string]any
	if err := json.Unmarshal([]byte(read("ifa_ssp-example.json")), &ssp); err != nil {
		t.Fatal(err)
	}
	md := ssp["system-security-plan"]["metadata"].(map[string]any)
	props, _ := md["props"].([]any)
	md["props"] = append(props,
		map[string]any{"name": "node-type", "ns": keys.NamespaceURI, "value": "system"},
		map[string]any{"name": "parent-uuid", "ns": keys.NamespaceURI, "value": boundary})
	sspBody, err := json.Marshal(ssp)
	if err != nil {
		t.Fatal(err)
	}
	f := newFake()
	f.add(SSP, "ifa", string(sspBody))
	f.add(SAP, "ifa", read("ifa_assessment-plan.json"))
	f.add(SAR, "ifa", read("ifa_assessment-results.json"))
	f.add(POAM, "ifa", read("ifa_plan-of-action-and-milestones.json"))
	f.add(Mapping, "ksi-crosswalk", readMapping(t))
	return f
}

// The acceptance measurement for #124: what Pull writes is what the mock
// serves, the boundary is keyed by SPARC's boundary uuid, and a second run
// with nothing changed transfers no bodies.
func TestPulledDocumentsAreWhatTheMockServes(t *testing.T) {
	const boundary = "6a1d2f8e-3c5b-4e7a-9f10-2b3c4d5e6f70"
	f := nistAsSPARC(t, boundary)
	cache, err := OpenCache(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, _ := start(t, f, func(cfg *Config) { cfg.Cache = cache })
	out := t.TempDir() + "/oscal"

	var log bytes.Buffer
	if code := Pull(context.Background(), c, out, &log); code != 0 {
		t.Fatalf("first pull exited %d: %s", code, log.String())
	}
	if f.sent != 5 {
		t.Fatalf("first pull transferred %d bodies, want 5", f.sent)
	}

	set, err := view.LoadFS(os.DirFS(out))
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(set, view.Options{RoleAliases: map[string]tree.Role{"owner": tree.SystemOwner}})
	if err != nil {
		t.Fatalf("the mock cannot build a view from the pulled folder: %v", err)
	}
	ps := v.Personas()
	if len(ps) != 1 || ps[0].NodeUUID != boundary {
		t.Fatalf("personas %+v, want the system owner on SPARC's boundary %s", ps, boundary)
	}
	if !strings.Contains(v.Summary(), "1 boundaries") {
		t.Errorf("summary: %s", v.Summary())
	}

	log.Reset()
	if code := Pull(context.Background(), c, out, &log); code != 0 {
		t.Fatalf("second pull exited %d: %s", code, log.String())
	}
	if f.sent != 5 || f.notMod != 5 {
		t.Fatalf("second pull: %d bodies sent in total, %d 304s; want 5 and 5", f.sent, f.notMod)
	}
	if strings.Count(log.String(), "0 transferred, 1 unchanged") != 5 {
		t.Errorf("second pull's log does not show five unchanged documents:\n%s", log.String())
	}
}

// #127 pulled SPARC's crosswalk before anything read it; P2-5 reads it for the
// KSI axis (#19). A pulled folder holding the crosswalk must serve exactly what
// the same folder without it serves on the 800-53 axis, and must draw the KSI
// axis through it, named in the heat. Without it the KSI axis is refused.
func TestAPulledMappingDrawsOnlyTheKSIAxis(t *testing.T) {
	const boundary = "6a1d2f8e-3c5b-4e7a-9f10-2b3c4d5e6f70"
	c, _ := start(t, nistAsSPARC(t, boundary))
	out := t.TempDir() + "/oscal"
	var log bytes.Buffer
	if code := Pull(context.Background(), c, out, &log); code != 0 {
		t.Fatalf("pull exited %d: %s", code, log.String())
	}
	const mapping = "mapping-ksi-crosswalk.json"
	if _, err := os.Stat(out + "/" + mapping); err != nil {
		t.Fatalf("the mapping was not written: %v", err)
	}
	without := t.TempDir() + "/without"
	if err := os.CopyFS(without, os.DirFS(out)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(without + "/" + mapping); err != nil {
		t.Fatal(err)
	}

	served := func(dir string) (string, *view.View) {
		t.Helper()
		set, err := view.LoadFS(os.DirFS(dir))
		if err != nil {
			t.Fatal(err)
		}
		v, err := view.New(set, view.Options{RoleAliases: map[string]tree.Role{"owner": tree.SystemOwner}})
		if err != nil {
			t.Fatal(err)
		}
		ps := v.Personas()
		if len(ps) != 1 {
			t.Fatalf("personas %+v, want one", ps)
		}
		heat, ok := v.Heat(ps[0].PartyUUID, boundary, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), view.AxisNIST)
		if !ok {
			t.Fatal("no heat for the boundary")
		}
		b, err := json.Marshal(map[string]any{
			"tree": v.Tree(), "heat": heat, "personas": ps, "problems": v.Problems(),
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(b), v
	}
	with, wv := served(out)
	base, bv := served(without)
	if with != base {
		t.Fatalf("a mapping in the folder changed the 800-53 answers:\nwith:    %s\nwithout: %s", with, base)
	}
	if err := bv.AxisAvailable(view.AxisKSI); !errors.Is(err, view.ErrNoCrosswalk) {
		t.Errorf("without the crosswalk the KSI axis is offered: %v", err)
	}
	p := wv.Personas()[0]
	ksi, ok := wv.Heat(p.PartyUUID, boundary, time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), view.AxisKSI)
	if !ok || ksi.Mapping == nil || ksi.Mapping.Title != view.KSICrosswalkTitle || ksi.Mapping.UUID != "51eb1536-8d94-4010-9eba-14f5836c4d36" {
		t.Errorf("the pulled crosswalk does not draw the KSI axis, or is not named: %+v", ksi)
	}
	if !strings.Contains(base, `"rows":[{`) {
		t.Fatalf("the heat has no rows, so the comparison proves nothing: %s", base)
	}
}
