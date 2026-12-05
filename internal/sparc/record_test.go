package sparc

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
)

// ledgered pulls bodies (SSP key -> body) into out, recording to the ledger
// at led.
func ledgered(t *testing.T, out, led string, bodies map[string]string) (int, string) {
	t.Helper()
	w, err := ledger.Open(context.Background(), led)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = w.Close() }()
	keys := map[Kind][]string{}
	for k := range bodies {
		keys[SSP] = append(keys[SSP], k)
	}
	f := fetcherWith(keys)
	f.bodies = bodies
	var log bytes.Buffer
	code := PullTo(context.Background(), f, out, &log, w)
	return code, log.String()
}

func readOut(t *testing.T, out, name string) []byte {
	t.Helper()
	root, err := os.OpenRoot(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type recorded struct {
	ledger.Event
	Path, Op, Role, Party, SHA256, UUID string
}

func entries(t *testing.T, led string) []recorded {
	t.Helper()
	r, err := ledger.OpenReader(context.Background(), led)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	if err := r.Verify(context.Background()); err != nil {
		t.Fatal(err)
	}
	var out []recorded
	err = r.Events(context.Background(), func(ev ledger.Event) error {
		var p struct {
			Path, Op, Role, Party, SHA256, UUID string
		}
		if err := json.Unmarshal(ev.Payload, &p); err != nil {
			return err
		}
		out = append(out, recorded{ev, p.Path, p.Op, p.Role, p.Party, p.SHA256, p.UUID})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func types(es []recorded) string {
	var s []string
	for _, e := range es {
		s = append(s, e.Type)
	}
	return strings.Join(s, " ")
}

func ledgerPaths(t *testing.T) (out, led string) {
	dir := t.TempDir()
	return filepath.Join(dir, "o"), filepath.Join(dir, "ledger.db")
}

func TestAPullRecordsEachDocumentAndEveryGrant(t *testing.T) {
	out, led := ledgerPaths(t)
	code, log := ledgered(t, out, led, map[string]string{"bgm": grantSSP(t)})
	if code != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	es := entries(t, led)
	if len(es) != 7 || es[0].Type != ledger.TypeDocumentReceived {
		t.Fatalf("entries: %s", types(es))
	}
	b := readOut(t, out, "ssp-bgm.json")
	if es[0].SHA256 != sha256Hex(b) || es[0].Path != "ssp-bgm.json" || es[0].UUID == "" {
		t.Errorf("document-received %+v does not describe the file written", es[0])
	}
	for _, e := range es[1:] {
		if e.Type != ledger.TypeGrantChanged || e.Op != "added" || e.Path != "ssp-bgm.json" {
			t.Errorf("entry %d: %+v", e.Seq, e)
		}
	}
	if !strings.Contains(log, "at entry 7, head "+es[6].Hash) {
		t.Errorf("the head was not reported:\n%s", log)
	}
}

func TestAnUnchangedDocumentRecordsNothing(t *testing.T) {
	out, led := ledgerPaths(t)
	ssp := grantSSP(t)
	ledgered(t, out, led, map[string]string{"bgm": ssp})
	if code, log := ledgered(t, out, led, map[string]string{"bgm": ssp}); code != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	if n := len(entries(t, led)); n != 7 {
		t.Errorf("%d entries after an unchanged second pull, want 7", n)
	}
}

// A grant change is its own entry, apart from the content edit that carried
// it (TM-1): the two entries after the edit's document-received.
func TestAHandedOverRoleIsRecordedApartFromTheEdit(t *testing.T) {
	out, led := ledgerPaths(t)
	ssp := grantSSP(t)
	ledgered(t, out, led, map[string]string{"bgm": ssp})
	if code, log := ledgered(t, out, led, map[string]string{"bgm": moveSystemOwner(t, ssp)}); code != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	es := entries(t, led)[7:]
	if types(es) != "document-received grant-changed grant-changed" {
		t.Fatalf("entries: %s", types(es))
	}
	if es[1].Op != "removed" || es[1].Party != "ca3593e0-7813-5676-a0ee-012cc44e8fb8" ||
		es[2].Op != "added" || es[2].Party != "11111111-1111-5111-8111-111111111111" {
		t.Errorf("grant entries %+v %+v", es[1], es[2])
	}
}

// A new ledger over a folder sparcpull already filled has seen none of its
// grants, so it records them all as added, although the log, which compares
// with the folder, reports none.
func TestANewLedgerOverAnExistingFolderStartsFromNoGrants(t *testing.T) {
	out, led := ledgerPaths(t)
	ssp := grantSSP(t)
	pullBodies(t, out, map[string]string{"bgm": ssp})
	code, log := ledgered(t, out, led, map[string]string{"bgm": ssp})
	if code != 0 || len(grantLines(log)) != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	if es := entries(t, led); len(es) != 7 {
		t.Errorf("entries: %s", types(es))
	}
}

func TestAPrunedSSPRecordsItsGrantsAndItsRemoval(t *testing.T) {
	out, led := ledgerPaths(t)
	ssp := grantSSP(t)
	other := oscalBody(SSP, "o")
	ledgered(t, out, led, map[string]string{"bgm": ssp, "other": other})
	before := len(entries(t, led))
	if code, log := ledgered(t, out, led, map[string]string{"other": other}); code != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	es := entries(t, led)[before:]
	if len(es) != 7 || es[6].Type != ledger.TypeDocumentRemoved || es[6].Path != "ssp-bgm.json" {
		t.Fatalf("entries: %s", types(es))
	}
	for _, e := range es[:6] {
		if e.Op != "removed" {
			t.Errorf("entry %d: %+v", e.Seq, e)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "ssp-bgm.json")); !os.IsNotExist(err) {
		t.Errorf("the file was not removed: %v", err)
	}
}

// A folder copy changed outside sparcpull is not the one the ledger
// recorded, so a change against it cannot be attributed. The document fails,
// keeps its copy, and nothing is recorded for it.
func TestACopyChangedOutsideSparcpullIsRefused(t *testing.T) {
	out, led := ledgerPaths(t)
	ssp := grantSSP(t)
	ledgered(t, out, led, map[string]string{"bgm": ssp})
	tampered := moveSystemOwner(t, ssp)
	if err := os.WriteFile(filepath.Join(out, "ssp-bgm.json"), []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(ssp, `"title": "`, `"title": "Edited `, 1)
	code, log := ledgered(t, out, led, map[string]string{"bgm": edited})
	if code != 1 || !strings.Contains(log, "not the one the ledger last recorded") {
		t.Fatalf("exit %d: %s", code, log)
	}
	if n := len(entries(t, led)); n != 7 {
		t.Errorf("%d entries; the refused document recorded something", n)
	}
	b := readOut(t, out, "ssp-bgm.json")
	if string(b) != tampered {
		t.Error("the refused document's copy was replaced")
	}
}

func TestAnUnreadableExportRecordsNothing(t *testing.T) {
	out, led := ledgerPaths(t)
	code, log := ledgered(t, out, led, map[string]string{"bgm": `{"system-security-plan": {"uuid": "x", "metadata": 7}}`})
	if code != 1 {
		t.Fatalf("exit %d: %s", code, log)
	}
	if n := len(entries(t, led)); n != 0 {
		t.Errorf("%d entries recorded for a document that was not written", n)
	}
}
