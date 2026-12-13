package api_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
	"github.com/risk-sentinel/sparc-horizon/internal/materialise"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// Both answer sources satisfy the interface the handlers take.
var (
	_ api.Source = (*view.View)(nil)
	_ api.Source = (*materialise.Materialiser)(nil)
)

var fixtureToday = time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)

func get(t *testing.T, h http.Handler, persona, path string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	r.Header.Set(api.PersonaHeader, persona)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	b, _ := io.ReadAll(w.Result().Body)
	return w.Code, string(b)
}

// The mock and `horizon serve` run these handlers over different sources: a
// view computed live, and a materialiser answering from storage. Every
// response over HTTP must be the same from both, refusals included, or the
// two servers have drifted (#19, P2-4).
func TestLiveAndMaterialisedServeTheSameResponses(t *testing.T) {
	set, err := view.LoadFS(os.DirFS("../../fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(set, view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	personas := append(v.Personas(), view.Persona{ID: "nobody", PartyUUID: "00000000-0000-5000-8000-000000000000"})
	m := materialise.New(v, materialise.NewMemory(), materialise.Options{Today: func() time.Time { return fixtureToday }, Engine: "test"})
	live := (&api.Server{Source: v, Personas: personas, Horizon: fixtureToday}).Handler()
	stored := (&api.Server{Source: m, Personas: personas, Horizon: fixtureToday}).Handler()

	compared, refused := 0, 0
	for _, p := range personas {
		for _, node := range v.MaterialisableNodes() {
			for _, at := range m.Buckets(node) {
				q := "?horizon=" + at.Format(view.DateLayout)
				for _, path := range []string{"/v1/nodes/" + node + "/heat" + q, "/v1/nodes/" + node + "/next-action" + q} {
					lc, lb := get(t, live, p.ID, path)
					sc, sb := get(t, stored, p.ID, path)
					if lc != sc || lb != sb {
						t.Fatalf("%s as %s: live %d %s\nstored %d %s", path, p.ID, lc, lb, sc, sb)
					}
					if lc == http.StatusNotFound {
						refused++
					} else {
						compared++
					}
				}
			}
		}
		lc, lb := get(t, live, p.ID, "/v1/tree")
		if sc, sb := get(t, stored, p.ID, "/v1/tree"); lc != sc || lb != sb {
			t.Fatalf("tree as %s differs", p.ID)
		}
	}
	if compared == 0 || refused == 0 {
		t.Fatalf("compared %d, refused %d: both must be non-zero", compared, refused)
	}
}

func TestAWriteEndpointIsNotImplemented(t *testing.T) {
	set, err := view.LoadFS(os.DirFS("../../fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(set, view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	h := (&api.Server{Source: v, Personas: v.Personas(), NotImplemented: "Not here."}).Handler()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/attestations", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusNotImplemented {
		t.Errorf("POST answered %d", w.Code)
	}
}

func fixtureServer(t *testing.T) (*view.View, http.Handler) {
	t.Helper()
	set, err := view.LoadFS(os.DirFS("../../fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(set, view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	static := fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}}
	demo := fstest.MapFS{"hud.html": {Data: []byte("<!doctype html>")}}
	return v, (&api.Server{Source: v, Personas: v.Personas(), Horizon: fixtureToday, Static: static, Demo: demo}).Handler()
}

// Every handler's answers and refusals, through the router.
func TestEveryEndpointAnswersAndRefuses(t *testing.T) {
	v, h := fixtureServer(t)
	var p view.Persona
	for _, q := range v.Personas() {
		if _, ok := v.Export(q.PartyUUID, "ods-portal"); ok {
			p = q
		}
	}
	node := ""
	for _, n := range v.MaterialisableNodes() {
		if v.Visible(p.PartyUUID, n) {
			node = n
		}
	}
	chain := ""
	for _, c := range v.Chains() {
		if _, ok := v.Chain(p.PartyUUID, c.Requirement); ok {
			chain = c.Requirement
		}
	}
	exp, ok := v.Export(p.PartyUUID, "ods-portal")
	heat, hok := v.Heat(p.PartyUUID, node, fixtureToday, view.AxisNIST)
	if !ok || !hok || len(heat.Columns) == 0 || chain == "" {
		t.Fatalf("premise: persona %s sees a node, a chain and ods-portal", p.ID)
	}
	for _, c := range []struct {
		persona, path string
		want          int
	}{
		{p.ID, "/v1/tree", 200},
		{"nobody-at-all", "/v1/tree", 401},
		{p.ID, "/v1/nodes/" + node + "/heat?horizon=2026-13-40", 400},
		{p.ID, "/v1/nodes/" + node + "/cell?col=" + heat.Columns[0], 200},
		{p.ID, "/v1/nodes/" + node + "/cell?col=%3Cscript%3E", 400},
		{p.ID, "/v1/nodes/00000000-0000-5000-8000-000000000000/cell?col=AC", 404},
		{p.ID, "/v1/controls/" + chain + "/chain", 200},
		{p.ID, "/v1/controls/not-a-uuid/chain", 404},
		{p.ID, "/v1/export/oscal/ods-portal", 200},
		{p.ID, "/v1/export/oscal/no-such-boundary", 404},
		{p.ID, exp.Documents[0].Href, 200},
		{p.ID, "/oscal/no-such-document.json", 404},
		{p.ID, "/mock/personas", 200},
		{"", "/healthz", 200},
		{"", "/", 200},
		{"", "/demo/hud.html", 200},
	} {
		if got, body := get(t, h, c.persona, c.path); got != c.want {
			t.Errorf("%s as %q: %d, want %d: %s", c.path, c.persona, got, c.want, body)
		}
	}
}

// Each surface carries its own policy, and static files are read-only.
func TestSurfacesCarryTheirPolicies(t *testing.T) {
	_, h := fixtureServer(t)
	for path, want := range map[string]string{"/v1/tree": api.CSPAPI, "/": api.CSPHUD, "/demo/hud.html": api.CSPDemo} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if got := w.Header().Get("Content-Security-Policy"); got != want {
			t.Errorf("%s: CSP %q, want %q", path, got, want)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: no nosniff", path)
		}
	}
	r := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, "/index.html", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusMethodNotAllowed || w.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("DELETE on a static file: %d, Allow %q", w.Code, w.Header().Get("Allow"))
	}
}

// With a ledger, every /v1/ answer states the head in a header and an export
// carries it as `ledger`; the mock, with no ledger, states neither.
func TestTheLedgerHeadIsStated(t *testing.T) {
	v, _ := fixtureServer(t)
	head := ledger.Head{ID: "led", Seq: 7, Hash: strings.Repeat("a", 64)}
	var p view.Persona
	for _, q := range v.Personas() {
		if _, ok := v.Export(q.PartyUUID, "ods-portal"); ok {
			p = q
		}
	}
	with := (&api.Server{Source: v, Personas: v.Personas(), Horizon: fixtureToday,
		Head: func() (ledger.Head, bool) { return head, true }}).Handler()
	without := (&api.Server{Source: v, Personas: v.Personas(), Horizon: fixtureToday}).Handler()

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/export/oscal/ods-portal", nil)
	r.Header.Set(api.PersonaHeader, p.ID)
	w := httptest.NewRecorder()
	with.ServeHTTP(w, r)
	if got := w.Header().Get(api.LedgerHeadHeader); got != "id=led; seq=7; hash="+head.Hash {
		t.Errorf("header %q", got)
	}
	if !strings.Contains(w.Body.String(), `"ledger":{"ledger-id":"led","seq":7,"hash":"`) {
		t.Errorf("export body %s", w.Body.String())
	}
	_, body := get(t, without, p.ID, "/v1/export/oscal/ods-portal")
	if strings.Contains(body, "ledger") {
		t.Errorf("the mock stated a ledger: %s", body)
	}
	// A refused export states nothing but the header.
	code, body := get(t, with, "nobody-at-all", "/v1/export/oscal/ods-portal")
	if code != http.StatusUnauthorized || strings.Contains(body, "ledger-id") {
		t.Errorf("refusal %d %s", code, body)
	}
}
