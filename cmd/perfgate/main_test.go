package main

import (
	"bytes"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
	"github.com/risk-sentinel/sparc-horizon/internal/fixtures"
	"github.com/risk-sentinel/sparc-horizon/internal/ingest"
	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
	"github.com/risk-sentinel/sparc-horizon/internal/materialise"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

func runOut(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(t.Context(), args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestUsage(t *testing.T) {
	for name, args := range map[string][]string{
		"nothing":         {},
		"unknown":         {"frobnicate"},
		"gen without out": {"gen"},
		"gen extra":       {"gen", "-out", t.TempDir(), "x"},
		"run without url": {"run"},
		"bad today":       {"run", "-url", "http://127.0.0.1:1", "-today", "2026-13-40"},
		"bad stored":      {"run", "-url", "http://127.0.0.1:1", "-stored", "0,soon"},
		"live is stored":  {"run", "-url", "http://127.0.0.1:1", "-stored", "0,3"},
		"zero min":        {"run", "-url", "http://127.0.0.1:1", "-min", "0"},
		"nothing there":   {"run", "-url", "http://127.0.0.1:1", "-timeout", "5s"},
	} {
		if code, _, errs := runOut(t, args...); code != 2 {
			t.Errorf("%s: exit %d, want 2: %s", name, code, errs)
		}
	}
}

// A live date must be computed on request: not a bucket, and not a decision
// date of any boundary in the scale set, which the materialiser also stores.
func TestLiveDatesAreNotBuckets(t *testing.T) {
	for _, l := range liveOffsets {
		if slices.Contains(materialise.Offsets, l) {
			t.Errorf("live offset %d is a default bucket", l)
		}
		day := fixtures.BaseDate.AddDate(0, 0, l).Format(view.DateLayout)
		for _, b := range fixtures.ScaleShape().Boundaries {
			if b.NextDecision == day {
				t.Errorf("live offset %d is %s's decision date", l, b.Name)
			}
		}
	}
}

// serveScale stands up the stack `horizon serve` runs, over the scale set as
// `perfgate gen` writes it and `horizon ingest` records it.
func serveScale(t *testing.T) string {
	t.Helper()
	ctx := t.Context()
	dir := t.TempDir()
	if code, _, errs := runOut(t, "gen", "-out", dir); code != 0 {
		t.Fatalf("gen: %s", errs)
	}
	w, err := ledger.Open(ctx, filepath.Join(t.TempDir(), "ledger.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = w.Close() })
	if _, err := ingest.Folder(ctx, w, dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	set, head, err := ingest.Load(ctx, w.Reader(), dir)
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(set, view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	day := fixtures.BaseDate
	m := materialise.New(v, materialise.NewMemory(), materialise.Options{Today: func() time.Time { return day }, Seq: head.Seq})
	if _, err := m.Warm(ctx); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer((&api.Server{Source: m, Personas: v.Personas(), Horizon: day}).Handler())
	t.Cleanup(srv.Close)
	return srv.URL
}

// The gate end to end over the real scale set and the real handlers, with a
// small minimum so the suite stays quick. CI runs it against the image with
// the full minimum.
func TestTheGateMeasuresTheScaleBoundary(t *testing.T) {
	if testing.Short() {
		t.Skip("generates and serves the 10,000-response set")
	}
	url := serveScale(t)
	summary := filepath.Join(t.TempDir(), "summary.md")
	code, out, errs := runOut(t, "run", "-url", url, "-min", "20", "-concurrency", "2", "-summary", summary)
	t.Log(out)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, errs)
	}
	for _, want := range []string{"PASS", "stored | boundary", "live | boundary", "stored | above", "live | above"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	root, err := os.OpenRoot(filepath.Dir(summary))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(filepath.Base(summary))
	if err != nil || !bytes.Contains(b, []byte("Performance gate")) {
		t.Errorf("summary %q %v", b, err)
	}

	// The same server, judged against a threshold nothing meets, fails.
	if code, _, _ := runOut(t, "run", "-url", url, "-min", "5", "-concurrency", "1", "-threshold", "1ns"); code != 1 {
		t.Errorf("an impossible threshold: exit %d, want 1", code)
	}
}
