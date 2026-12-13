package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

var fixtureToday = time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)

// fixtureServer answers the read contract over the fixtures with
// internal/view, as cmd/mockserver does, so this package can audit something
// without importing a command. cmd/mockserver's own audit test runs the real
// router.
func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(fixtureHandler(t))
}

func fixtureHandler(t *testing.T) http.Handler {
	t.Helper()
	set, err := view.LoadFS(os.DirFS("../../fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(set, view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return handlerOver(v)
}

// handlerOver answers the read contract over one view.
func handlerOver(v *view.View) http.Handler {
	personas := v.Personas()
	party := func(r *http.Request) string {
		for _, p := range personas {
			if p.ID == r.Header.Get(PersonaHeader) {
				return p.PartyUUID
			}
		}
		return ""
	}
	at := func(r *http.Request) time.Time {
		h, _ := view.ParseHorizon(r.URL.Query().Get("horizon"), fixtureToday)
		return h
	}
	send := func(w http.ResponseWriter, x any, ok bool) {
		if !ok {
			http.NotFound(w, nil)
			return
		}
		_ = json.NewEncoder(w).Encode(x)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /mock/personas", func(w http.ResponseWriter, _ *http.Request) { _ = json.NewEncoder(w).Encode(personas) })
	mux.HandleFunc("GET /v1/tree", func(w http.ResponseWriter, r *http.Request) {
		n := v.Authorizer().Subtree(party(r))
		send(w, n, n != nil)
	})
	axis := func(w http.ResponseWriter, r *http.Request) (view.Axis, bool) {
		a, err := view.ParseAxis(r.URL.Query().Get("axis"))
		if err == nil {
			err = v.AxisAvailable(a)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return "", false
		}
		return a, true
	}
	mux.HandleFunc("GET /v1/nodes/{id}/heat", func(w http.ResponseWriter, r *http.Request) {
		if a, ok := axis(w, r); ok {
			x, ok := v.Heat(party(r), r.PathValue("id"), at(r), a)
			send(w, x, ok)
		}
	})
	mux.HandleFunc("GET /v1/nodes/{id}/cell", func(w http.ResponseWriter, r *http.Request) {
		if a, ok := axis(w, r); ok {
			x, ok := v.Cell(party(r), r.PathValue("id"), r.URL.Query().Get("col"), at(r), a)
			send(w, x, ok)
		}
	})
	mux.HandleFunc("GET /v1/nodes/{id}/next-action", func(w http.ResponseWriter, r *http.Request) {
		x, ok := v.NextAction(party(r), r.PathValue("id"), at(r))
		send(w, x, ok)
	})
	mux.HandleFunc("GET /v1/controls/{id}/chain", func(w http.ResponseWriter, r *http.Request) {
		x, ok := v.Chain(party(r), r.PathValue("id"))
		send(w, x, ok)
	})
	mux.HandleFunc("GET /v1/export/oscal/{id}", func(w http.ResponseWriter, r *http.Request) {
		x, ok := v.Export(party(r), r.PathValue("id"))
		send(w, x, ok)
	})
	mux.HandleFunc("GET /oscal/{name...}", func(w http.ResponseWriter, r *http.Request) {
		b, ok := v.Document(party(r), "/oscal/"+r.PathValue("name"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b))
	})
	return mux
}

func TestAnHonestServerPasses(t *testing.T) {
	srv := fixtureServer(t)
	defer srv.Close()
	r, err := Run(context.Background(), Options{Base: srv.URL, Today: fixtureToday, HTTP: srv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range r.Mismatches {
		t.Error(m)
	}
	if e := r.Empty(); len(e) > 0 || r.Cells == 0 || r.Chains == 0 {
		t.Errorf("compared too little: %+v (empty %v)", r, e)
	}
	// Derived personas reach every boundary in the fixtures, unlike the
	// three the served personas.json names.
	if r.Boundaries != 7 {
		t.Errorf("%d boundaries audited, want all 7", r.Boundaries)
	}
}

func TestADivergentAnswerIsReported(t *testing.T) {
	honest := fixtureHandler(t)
	lying := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/next-action"):
			http.Error(w, `{"node":"x"}`, http.StatusOK)
		case strings.HasSuffix(r.URL.Path, "/chain"):
			http.Error(w, "gone", http.StatusInternalServerError)
		default:
			honest.ServeHTTP(w, r)
		}
	}))
	defer lying.Close()
	r, err := Run(context.Background(), Options{Base: lying.URL, Today: fixtureToday, HTTP: lying.Client()})
	if err != nil {
		t.Fatal(err)
	}
	var recompute, status bool
	for _, m := range r.Mismatches {
		recompute = recompute || strings.Contains(m.Path, "/next-action") && strings.Contains(m.Detail, "the exports recompute")
		status = status || strings.Contains(m.Path, "/chain") && strings.Contains(m.Detail, "served 500")
	}
	if !recompute || !status {
		t.Errorf("a wrong next action reported=%v, a failed chain reported=%v: %v", recompute, status, r.Mismatches)
	}
}

// A server that places controls through a crosswalk other than the one it
// exports is caught on the KSI axis (#19, P2-5): its KSI answers do not
// recompute from the exports, while its 800-53 answers still do.
func TestAKSIAxisDrawnThroughAnUnexportedCrosswalkIsReported(t *testing.T) {
	const crosswalk = "oscal/mapping-fedramp-20x-ksi.json"
	files := map[string][]byte{}
	root := os.DirFS("../../fixtures")
	if err := fs.WalkDir(root, "oscal", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		files[p], err = fs.ReadFile(root, p)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	// Every IAM indicator is moved to SVC: same documents, other placement.
	files[crosswalk] = bytes.ReplaceAll(files[crosswalk], []byte(`"ksi-iam-`), []byte(`"ksi-svc-`))
	other, err := view.New(view.LoadFiles(files), view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	honest, misplaced := fixtureHandler(t), handlerOver(other)
	lying := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("axis") == "ksi" {
			misplaced.ServeHTTP(w, r)
			return
		}
		honest.ServeHTTP(w, r)
	}))
	defer lying.Close()
	r, err := Run(context.Background(), Options{Base: lying.URL, Today: fixtureToday, HTTP: lying.Client()})
	if err != nil {
		t.Fatal(err)
	}
	var ksi int
	for _, m := range r.Mismatches {
		if !strings.Contains(m.Path, "axis=ksi") {
			t.Errorf("an 800-53 answer disagrees: %s", m)
		}
		ksi++
	}
	if ksi == 0 {
		t.Error("KSI answers drawn through another crosswalk were not reported")
	}
}

func TestAnUnreachableServerIsAnError(t *testing.T) {
	if _, err := Run(context.Background(), Options{Base: "http://127.0.0.1:1", Today: fixtureToday}); err == nil {
		t.Error("no error from a server that is not there")
	}
}
