package mock

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/audit"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// The recompute audit passes against this server over both corpora: every
// answer it gives recomputes from the documents its exports carry (#19,
// P2-2). The image runs the same audit in container.yml; this is the same
// check without a container, so a failure shows up in `go test` first.
func TestEveryAnswerRecomputesFromTheExports(t *testing.T) {
	nist := time.Date(2023, 6, 15, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name    string
		dir     string
		today   time.Time
		aliases view.RoleAliases
	}{
		{"fixtures", "../../fixtures", fixtureHorizon, nil},
		{"nist", "../../internal/oscal/testdata/nist", nist, view.RoleAliases{"owner": "system-owner"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, err := newServerWith(os.DirFS(c.dir), config{horizon: c.today, aliases: c.aliases})
			if err != nil {
				t.Fatal(err)
			}
			srv := httptest.NewServer(s.routes())
			defer srv.Close()
			r, err := audit.Run(context.Background(), audit.Options{
				Base: srv.URL, Today: c.today, RoleAliases: map[string]tree.Role(c.aliases), HTTP: srv.Client(),
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range r.Mismatches {
				t.Error(m)
			}
			if empty := r.Empty(); len(empty) > 0 {
				t.Errorf("compared nothing for %v: %+v", empty, r)
			}
			t.Logf("%+v", struct{ P, B, D, Dt, N, C, Ch, Cmp int }{r.Personas, r.Boundaries, r.Documents, r.Dates, r.Nodes, r.Cells, r.Chains, r.Compared})
		})
	}
}

// tampered wraps the server and rewrites the responses on paths that match.
func tampered(h http.Handler, match string, rewrite func([]byte) []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, match) {
			h.ServeHTTP(w, r)
			return
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		for k, v := range rec.Header() {
			w.Header()[k] = v
		}
		w.Header().Del("Content-Length")
		w.WriteHeader(rec.Code)
		_, _ = w.Write(rewrite(rec.Body.Bytes()))
	})
}

// The audit can fail: each of the ways a server can disagree with its own
// exports is planted, and each must be reported. Without this, a green audit
// could equally mean an audit that stopped comparing.
func TestTheAuditDetectsADivergentServer(t *testing.T) {
	s, err := newServerWith(os.DirFS("../../fixtures"), config{horizon: fixtureHorizon})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		match   string
		rewrite func([]byte) []byte
		want    string
	}{
		{"a cell that disagrees with its documents", "/cell", func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"state":"degraded"`), []byte(`"state":"nominal"`), 1)
		}, "the exports recompute"},
		{"heat computed from a document the export omits", "/v1/export/oscal/", func(b []byte) []byte {
			var e view.Export
			if json.Unmarshal(b, &e) != nil {
				return b
			}
			kept := e.Documents[:0]
			for _, d := range e.Documents {
				if d.Model != "plan-of-action-and-milestones" && d.Model != "assessment-results" {
					kept = append(kept, d)
				}
			}
			e.Documents = kept
			out, _ := json.Marshal(e)
			return append(out, '\n')
		}, "the exports recompute"},
		{"a document whose bytes are not the ones the export hashed", "/oscal/ar-", func(b []byte) []byte {
			return append(b, ' ')
		}, "bytes hash to"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(tampered(s.routes(), c.match, c.rewrite))
			defer srv.Close()
			r, err := audit.Run(context.Background(), audit.Options{Base: srv.URL, Today: fixtureHorizon, HTTP: srv.Client()})
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, m := range r.Mismatches {
				found = found || strings.Contains(m.Detail, c.want)
			}
			if !found {
				t.Fatalf("planted divergence not reported; %d mismatches: %v", len(r.Mismatches), r.Mismatches)
			}
		})
	}
}

// A run that compared nothing names what it did not compare, so the command
// can refuse to call it a pass.
func TestAnEmptyRunIsNotAPass(t *testing.T) {
	if got := (audit.Report{}).Empty(); len(got) != 6 {
		t.Errorf("an empty report lists %v, want every dimension", got)
	}
	full := audit.Report{Personas: 1, Boundaries: 1, Documents: 1, Dates: 1, Nodes: 1, Compared: 1}
	if got := full.Empty(); len(got) != 0 {
		t.Errorf("a full report lists %v", got)
	}
}
