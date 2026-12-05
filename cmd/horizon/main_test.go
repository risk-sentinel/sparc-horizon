package main

import (
	"bytes"
	"context"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
)

func runOut(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(t.Context(), args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestTheCommands(t *testing.T) {
	if code, out, _ := runOut(t, "help"); code != 0 || !strings.Contains(out, "serve") {
		t.Errorf("help: %d %q", code, out)
	}
	if code, _, errs := runOut(t, "frobnicate"); code != 2 || !strings.Contains(errs, "unknown command") {
		t.Errorf("unknown: %d %q", code, errs)
	}
	// tests/fips/check.sh reads -version from stdout, with no notice.
	for _, args := range [][]string{{"-version"}, {"serve", "-version"}, {"rebuild", "-version"}, {"ingest", "-version"}, {"mock", "-version"}} {
		code, out, errs := runOut(t, args...)
		if code != 0 || !strings.Contains(out, "fips140") || strings.Contains(errs, "deprecated") {
			t.Errorf("%v: %d %q %q", args, code, out, errs)
		}
	}
	// The flags-only form is the mock, with a notice.
	if code, _, errs := runOut(t, "-dir", "/no/such/folder"); code != 2 || !strings.Contains(errs, "deprecated") {
		t.Errorf("flags-only: %d %q", code, errs)
	}
}

func TestServeRefusesWhatItCannotDoSafely(t *testing.T) {
	dir := t.TempDir()
	led, cache := filepath.Join(dir, "l.db"), filepath.Join(dir, "c.db")
	base := []string{"serve", "-ledger", led, "-cache", cache, "-dir", "../../fixtures"}
	cases := map[string][]string{
		"no ledger":       {"serve", "-cache", cache, "-dir", "x"},
		"no cache":        {"serve", "-ledger", led, "-dir", "x"},
		"no dir":          {"serve", "-ledger", led, "-cache", cache},
		"cache is ledger": {"serve", "-ledger", led, "-cache", led, "-dir", "x"},
		"not loopback":    append(base, "-addr", "0.0.0.0:8080"),
		"a host name":     append(base, "-addr", "horizon.example:8080"),
		"bad horizon":     append(base, "-horizon", "2026-13-40"),
		"poll too fast":   append(base, "-poll", "10ms"),
		"unexpected arg":  append(base, "extra"),
	}
	for name, args := range cases {
		if code, _, errs := runOut(t, args...); code != 2 {
			t.Errorf("%s: exit %d, want 2: %s", name, code, errs)
		}
	}
	t.Setenv("HORIZON_OIDC_ISSUER", "https://idp.example")
	if code, _, errs := runOut(t, base...); code != 2 || !strings.Contains(errs, "#191") {
		t.Errorf("an issuer without sign-in: %d %s", code, errs)
	}
	t.Setenv("HORIZON_OIDC_ISSUER", "")
	t.Setenv("HORIZON_BUCKETS", "0,soon")
	if code, _, _ := runOut(t, base...); code != 2 {
		t.Errorf("bad HORIZON_BUCKETS: %d", code)
	}
}

func TestLoopback(t *testing.T) {
	for addr, want := range map[string]bool{
		"127.0.0.1:8080": true, "[::1]:8080": true, "localhost:8080": true, "127.0.0.2:80": true,
		"0.0.0.0:8080": false, ":8080": false, "10.0.0.1:8080": false, "horizon:8080": false, "nonsense": false,
	} {
		if got := loopback(addr); got != want {
			t.Errorf("%s: %v", addr, got)
		}
	}
}

func TestIngestThenRebuild(t *testing.T) {
	dir := t.TempDir()
	led, cache := filepath.Join(dir, "l.db"), filepath.Join(dir, "c.db")
	if code, _, errs := runOut(t, "ingest", "-ledger", led, "-dir", "../../fixtures"); code != 0 || !strings.Contains(errs, "29 recorded") {
		t.Fatalf("ingest: %d %s", code, errs)
	}
	code, _, errs := runOut(t, "rebuild", "-ledger", led, "-cache", cache, "-dir", "../../fixtures", "-horizon", "2026-10-15")
	if code != 0 || !strings.Contains(errs, "for 11 nodes") {
		t.Fatalf("rebuild: %d %s", code, errs)
	}
	if code, _, errs := runOut(t, "ingest", "-ledger", led); code != 2 {
		t.Errorf("ingest without -dir: %d %s", code, errs)
	}
	if code, _, errs := runOut(t, "rebuild", "-ledger", filepath.Join(dir, "absent.db"), "-cache", cache, "-dir", "../../fixtures"); code != 1 {
		t.Errorf("rebuild of a missing ledger: %d %s", code, errs)
	}
}

func copyFolder(t *testing.T, src string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "docs")
	fsys := os.DirFS(src)
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		b, err := fs.ReadFile(fsys, p)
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

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

func headOf(t *testing.T, url string) (int, string) {
	t.Helper()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, ""
	}
	_ = resp.Body.Close()
	return resp.StatusCode, resp.Header.Get(api.LedgerHeadHeader)
}

// serve answers from the ledger, states its head, and follows the ledger when
// another process appends to it.
func TestServeFollowsTheLedger(t *testing.T) {
	docs := copyFolder(t, "../../fixtures")
	dir := t.TempDir()
	led, cache := filepath.Join(dir, "l.db"), filepath.Join(dir, "c.db")
	if code, _, errs := runOut(t, "ingest", "-ledger", led, "-dir", docs); code != 0 {
		t.Fatalf("ingest: %s", errs)
	}
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan int, 1)
	var errb bytes.Buffer
	go func() {
		done <- run(ctx, []string{"serve", "-ledger", led, "-cache", cache, "-dir", docs, "-addr", addr, "-poll", "1s"}, &bytes.Buffer{}, &errb)
	}()
	url := "http://" + addr + "/v1/tree"
	var first string
	for range 50 {
		if code, h := headOf(t, url); code == http.StatusOK {
			first = h
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(first, "seq=70") {
		cancel()
		t.Fatalf("head %q at start\n%s", first, errb.String())
	}

	root, err := os.OpenRoot(filepath.Join(docs, "oscal"))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := root.ReadFile("ar-ods-portal.json")
	_ = root.WriteFile("ar-ods-portal.json", append(b, '\n'), 0o600)
	_ = root.Close()
	if code, _, errs := runOut(t, "ingest", "-ledger", led, "-dir", docs); code != 0 {
		t.Fatalf("second ingest: %s", errs)
	}
	moved := false
	for range 50 {
		if _, h := headOf(t, url); strings.Contains(h, "seq=71") {
			moved = true
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	cancel()
	if code := <-done; code != 0 {
		t.Errorf("serve exited %d", code)
	}
	if !moved {
		t.Fatalf("serve did not follow the ledger to entry 71\n%s", errb.String())
	}
}
