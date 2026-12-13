package ingest

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// copyFixtures copies the fixture federation into a folder a test may edit.
func copyFixtures(t *testing.T) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "docs")
	src := os.DirFS("../../fixtures")
	err := fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func openLedger(t *testing.T) *ledger.Writer {
	t.Helper()
	w, err := ledger.Open(context.Background(), filepath.Join(t.TempDir(), "ledger.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	return w
}

func edit(t *testing.T, dir, name string, f func([]byte) []byte) {
	t.Helper()
	root, err := os.OpenRoot(filepath.Join(dir, "oscal"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(name, f(b), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAFolderIsRecordedOnceAndThenUnchanged(t *testing.T) {
	ctx := context.Background()
	dir := copyFixtures(t)
	w := openLedger(t)
	r, err := Folder(ctx, w, dir, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	// 7 SSPs, 7 plans, 7 results, 7 POA&Ms, the component definition and the
	// KSI crosswalk; catalogs, profiles and the API goldens are not what the
	// engine reads.
	if r.Read != 30 || r.Recorded != 30 || r.Grants == 0 || r.Skipped == 0 {
		t.Fatalf("first ingest: %+v", r)
	}
	again, err := Folder(ctx, w, dir, io.Discard)
	if err != nil || again.Recorded != 0 || again.Unchanged != 30 || again.Grants != 0 {
		t.Fatalf("second ingest: %+v %v", again, err)
	}
	if err := w.Reader().Verify(ctx); err != nil {
		t.Fatal(err)
	}
}

// A role handed to another party is two grant entries against what the
// ledger last recorded, although the earlier file is gone.
func TestAnEditInPlaceIsAttributedAgainstTheLedger(t *testing.T) {
	ctx := context.Background()
	dir := copyFixtures(t)
	w := openLedger(t)
	if _, err := Folder(ctx, w, dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	before, _ := w.Reader().Head(ctx)
	const owner, other = "ca3593e0-7813-5676-a0ee-012cc44e8fb8", "11111111-1111-5111-8111-111111111111"
	edit(t, dir, "ssp-bgm-grants.json", func(b []byte) []byte {
		i := bytes.Index(b, []byte(`"responsible-parties"`))
		return append(b[:i:i], bytes.Replace(b[i:], []byte(owner), []byte(other), 1)...)
	})
	r, err := Folder(ctx, w, dir, io.Discard)
	if err != nil || r.Recorded != 1 || r.Grants != 2 {
		t.Fatalf("%+v %v", r, err)
	}
	var ops []string
	_ = w.Reader().Events(ctx, func(ev ledger.Event) error {
		if ev.Seq > before.Seq && ev.Type == ledger.TypeGrantChanged {
			ops = append(ops, string(ev.Payload))
		}
		return nil
	})
	if len(ops) != 2 || !strings.Contains(ops[0], `"op":"removed"`) || !strings.Contains(ops[0], owner) ||
		!strings.Contains(ops[1], `"op":"added"`) || !strings.Contains(ops[1], other) {
		t.Errorf("grant entries %v", ops)
	}
}

func TestARemovedDocumentTakesItsGrantsWithIt(t *testing.T) {
	ctx := context.Background()
	dir := copyFixtures(t)
	w := openLedger(t)
	if _, err := Folder(ctx, w, dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	g, _ := w.Reader().Grants(ctx, "oscal/ssp-bgm-grants.json")
	if len(g) == 0 {
		t.Fatal("premise: the SSP declares grants")
	}
	if err := os.Remove(filepath.Join(dir, "oscal", "ssp-bgm-grants.json")); err != nil {
		t.Fatal(err)
	}
	r, err := Folder(ctx, w, dir, io.Discard)
	if err != nil || r.Removed != 1 || r.Grants != len(g) {
		t.Fatalf("%+v %v", r, err)
	}
	docs, _ := w.Reader().Documents(ctx)
	for _, d := range docs {
		if d.Path == "oscal/ssp-bgm-grants.json" {
			t.Error("the removed document is still held")
		}
	}
	if left, _ := w.Reader().Grants(ctx, "oscal/ssp-bgm-grants.json"); len(left) != 0 {
		t.Errorf("%d grants left on a removed SSP", len(left))
	}
}

// A document that cannot be recorded is a failure, and nothing is removed:
// a folder read in part must not look like a folder whose documents left.
func TestAFailureRemovesNothing(t *testing.T) {
	ctx := context.Background()
	dir := copyFixtures(t)
	w := openLedger(t)
	if _, err := Folder(ctx, w, dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(dir, "oscal", "ssp-bgm-payments.json"))
	edit(t, dir, "ssp-bgm-grants.json", func(b []byte) []byte {
		// An empty role-id: grants.Read refuses it rather than skip it.
		i := bytes.Index(b, []byte(`"responsible-parties"`))
		return append(b[:i:i], bytes.Replace(b[i:], []byte(`"role-id": "system-owner"`), []byte(`"role-id": ""`), 1)...)
	})
	r, err := Folder(ctx, w, dir, io.Discard)
	if !errors.Is(err, ErrFailed) || len(r.Failures) == 0 || r.Removed != 0 {
		t.Fatalf("%+v %v", r, err)
	}
}

// Load serves only what the ledger recorded: a file changed since is refused
// by name, and the set it returns is the engine's input.
func TestLoadRefusesWhatTheLedgerDidNotRecord(t *testing.T) {
	ctx := context.Background()
	dir := copyFixtures(t)
	w := openLedger(t)
	if _, err := Folder(ctx, w, dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	set, head, err := Load(ctx, w.Reader(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := view.New(set, view.Options{}); err != nil {
		t.Fatal(err)
	}
	if h, _ := w.Reader().Head(ctx); h != head {
		t.Errorf("Load's head %+v is not the ledger's %+v", head, h)
	}
	edit(t, dir, "ar-ods-portal.json", func(b []byte) []byte { return append(b, '\n') })
	_, _, err = Load(ctx, w.Reader(), dir)
	if !errors.Is(err, ErrMismatch) || !strings.Contains(err.Error(), "oscal/ar-ods-portal.json") {
		t.Fatalf("want ErrMismatch naming the file, got %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "oscal", "ar-ods-portal.json")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(ctx, w.Reader(), dir); !errors.Is(err, ErrMismatch) {
		t.Fatalf("a missing file: want ErrMismatch, got %v", err)
	}
}

func TestOnlyTheModelsTheEngineReadsAreClassified(t *testing.T) {
	for in, want := range map[string]string{
		`{"system-security-plan":{"uuid":"u"}}`: "ssp",
		`{"assessment-results":{"uuid":"u"}}`:   "sar",
		`{"component-definition":{"uuid":"u"}}`: "cdef",
		`{"catalog":{"uuid":"u"}}`:              "",
		`[{"id":"ao"}]`:                         "",
		`{"a":1,"b":2}`:                         "",
		`not json`:                              "",
	} {
		if got, _ := classify([]byte(in)); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}
