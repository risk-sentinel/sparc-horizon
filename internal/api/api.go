// Package api serves API v0's read endpoints over a Source of answers.
//
// The handlers were the mock's (cmd/mockserver) and are shared now, so the
// mock, which computes every answer live from a folder, and `horizon serve`,
// which answers from materialised projections over the ledger (#19, P2-4),
// cannot drift apart. Everything a response says comes from the Source;
// everything about how it is said (the refusal rule, the error shapes, the
// security headers) is here, once.
//
// What it enforces is the contract's refusal rule: a node outside the
// caller's tree is **404**, indistinguishable from one that does not exist.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// PersonaHeader picks the caller where no one signs in: the mock, and
// `horizon serve` on loopback.
const PersonaHeader = "X-Horizon-Persona"

const (
	contentType = "Content-Type"
	mediaJSON   = "application/json"
)

// Content-Security-Policy per surface (SC-18): the browser runs only the
// HUD's own code. The HUD loads one script and one stylesheet from its own
// origin and talks only to it; every document string it draws is untrusted,
// so nothing inline is allowed. The API answers JSON that no browser should
// execute or frame. The demos are single files with inline code and Google
// Fonts, and are throwaway (#122).
const (
	CSPHUD  = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	CSPAPI  = "default-src 'none'; frame-ancestors 'none'"
	CSPDemo = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
)

// Path components are matched rather than trusted.
var (
	uuidRe = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)
	colRe  = regexp.MustCompile(`^[A-Za-z0-9.-]{1,16}$`)
)

// Source answers the read endpoints for a party. Every method applies the
// refusal rule itself: false means "no such thing, or not yours", and the
// handler cannot tell which.
type Source interface {
	Subtree(party string) *tree.Node
	// AxisAvailable says why an axis cannot be drawn over the documents, or
	// nil. It does not depend on the caller.
	AxisAvailable(axis view.Axis) error
	Heat(party, id string, at time.Time, axis view.Axis) (view.Heat, bool)
	Cell(party, id, col string, at time.Time, axis view.Axis) (view.CellDetail, bool)
	NextAction(party, id string, at time.Time) (view.NextAction, bool)
	Chain(party, requirement string) (view.Chain, bool)
	Export(party, ref string) (view.Export, bool)
	Document(party, href string) ([]byte, bool)
}

// Server is the HTTP surface over a Source.
type Server struct {
	Source   Source
	Personas []view.Persona
	// Horizon is the date a request without one projects to.
	Horizon time.Time
	// Static, when set, is served at `/`: the HUD (web/dist). The API stays
	// under `/v1/`.
	Static fs.FS
	// Demo, when set, is served at `/demo/`: the static design demos, which
	// carry their own synthetic data and inline code, so a looser policy.
	Demo fs.FS
	// NotImplemented begins the 501 detail for a write endpoint.
	NotImplemented string
	// Head, when set, is the ledger head the answers were computed at. Every
	// /v1/ response carries it in LedgerHeadHeader, and an export carries it
	// as `ledger`, so an auditor knows which ledger state an answer came from
	// and can compare it with the anchored one (TM-4). The mock has no ledger
	// and leaves it nil.
	Head func() (ledger.Head, bool)
}

// LedgerHeadHeader carries the ledger head on every /v1/ response from a
// server with a ledger: `id=<ledger id>; seq=<n>; hash=<hex sha-256>`.
const LedgerHeadHeader = "X-Horizon-Ledger-Head"

// Handler is the router. It is separate from any main so the refusal rule can
// be tested through it rather than by calling handlers directly: the rule is
// only worth anything as an HTTP response.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/tree", s.tree)
	mux.HandleFunc("GET /v1/nodes/{id}/heat", s.heat)
	mux.HandleFunc("GET /v1/nodes/{id}/cell", s.cell)
	mux.HandleFunc("GET /v1/nodes/{id}/next-action", s.nextAction)
	mux.HandleFunc("GET /v1/controls/{uuid}/chain", s.chain)
	mux.HandleFunc("GET /v1/export/oscal/{boundary}", s.export)
	// Not a contract path: the href an export returns has to resolve.
	mux.HandleFunc("GET /oscal/{name...}", s.document)
	// Not a contract path either: the HUD's persona picker, where the caller
	// is chosen rather than signed in.
	mux.HandleFunc("GET /mock/personas", s.personaList)
	mux.HandleFunc("/v1/", s.notImplemented)
	mux.HandleFunc("GET /healthz", Healthz)
	if s.Demo != nil {
		mux.Handle("/demo/", http.StripPrefix("/demo", Files(s.Demo, CSPDemo)))
	}
	if s.Static != nil {
		// Registered for every method and narrowed in Files: "GET /" would
		// conflict with the method-less "/v1/" above, since each pattern is
		// more specific than the other in one dimension.
		mux.Handle("/", Files(s.Static, CSPHUD))
	}
	return SecureHeaders(s.stateHead(mux))
}

// stateHead sets LedgerHeadHeader on every /v1/ response when there is a
// ledger.
func (s *Server) stateHead(next http.Handler) http.Handler {
	if s.Head == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			if h, ok := s.Head(); ok {
				w.Header().Set(LedgerHeadHeader, fmt.Sprintf("id=%s; seq=%d; hash=%s", h.ID, h.Seq, h.Hash))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// SecureHeaders sets the API's policy on every response; Files replaces it
// with the policy for the surface it serves.
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", CSPAPI)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// Files serves a directory read-only under the given policy.
func Files(fsys fs.FS, csp string) http.Handler {
	fileServer := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Static files are read-only.")
			return
		}
		w.Header().Set("Content-Security-Policy", csp)
		fileServer.ServeHTTP(w, r)
	})
}

// personaList answers the persona picker, in the shape of personas.json.
func (s *Server) personaList(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set(contentType, mediaJSON)
	_ = json.NewEncoder(w).Encode(s.Personas)
}

// Healthz answers liveness only: a server is built only over a set with an
// SSP, so a process that is up is a process that loaded one.
func Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set(contentType, mediaJSON)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// who resolves the caller, by persona id or party UUID. Defaulting to the
// first persona keeps a bare curl useful; naming an unknown one is an error
// rather than a silent fallback.
func (s *Server) who(r *http.Request) (view.Persona, bool) {
	want := r.Header.Get(PersonaHeader)
	if want == "" && len(s.Personas) > 0 {
		return s.Personas[0], true
	}
	for _, p := range s.Personas {
		if p.ID == want || (want != "" && strings.EqualFold(p.PartyUUID, want)) {
			return p, true
		}
	}
	return view.Persona{}, false
}

func (s *Server) caller(w http.ResponseWriter, r *http.Request) (view.Persona, bool) {
	p, ok := s.who(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unknown_persona",
			"Set "+PersonaHeader+" to a persona id or party UUID; the server logs them at startup.")
		return view.Persona{}, false
	}
	return p, true
}

// horizonOf reads the request's horizon, answering 400 for a malformed one.
func (s *Server) horizonOf(w http.ResponseWriter, r *http.Request) (time.Time, bool) {
	t, err := view.ParseHorizon(r.URL.Query().Get("horizon"), s.Horizon)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "bad_horizon", err.Error())
		return time.Time{}, false
	}
	return t, true
}

// request resolves the caller, the node id and the horizon.
func (s *Server) request(w http.ResponseWriter, r *http.Request) (view.Persona, string, time.Time, bool) {
	p, ok := s.caller(w, r)
	if !ok {
		return view.Persona{}, "", time.Time{}, false
	}
	at, ok := s.horizonOf(w, r)
	if !ok {
		return view.Persona{}, "", time.Time{}, false
	}
	return p, r.PathValue("id"), at, true
}

// axisOf reads the request's axis: 400 for one the contract does not name,
// 409 for one these documents cannot draw (the KSI axis with no crosswalk, or
// two). Neither depends on the node, so neither tells a caller anything the
// 404 rule hides.
func (s *Server) axisOf(w http.ResponseWriter, r *http.Request) (view.Axis, bool) {
	axis, err := view.ParseAxis(r.URL.Query().Get("axis"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "bad_axis", err.Error())
		return "", false
	}
	if err := s.Source.AxisAvailable(axis); err != nil {
		WriteError(w, http.StatusConflict, "axis_unavailable", err.Error()+".")
		return "", false
	}
	return axis, true
}

func send(w http.ResponseWriter, v any, ok bool) {
	if !ok {
		notFound(w)
		return
	}
	w.Header().Set(contentType, mediaJSON)
	_ = json.NewEncoder(w).Encode(v)
}

func notFound(w http.ResponseWriter) {
	WriteError(w, http.StatusNotFound, "not_found",
		"No such node, or you hold no role on it. These are deliberately indistinguishable.")
}

// WriteError answers with the contract's error shape.
func WriteError(w http.ResponseWriter, code int, err, detail string) {
	w.Header().Set(contentType, mediaJSON)
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err, "detail": detail})
}

// tree is the caller's tree: every node they hold a role on or beneath.
func (s *Server) tree(w http.ResponseWriter, r *http.Request) {
	p, ok := s.caller(w, r)
	if !ok {
		return
	}
	sub := s.Source.Subtree(p.PartyUUID)
	send(w, sub, sub != nil)
}

func (s *Server) heat(w http.ResponseWriter, r *http.Request) {
	p, id, at, ok := s.request(w, r)
	if !ok {
		return
	}
	axis, ok := s.axisOf(w, r)
	if !ok {
		return
	}
	h, found := s.Source.Heat(p.PartyUUID, id, at, axis)
	send(w, h, found)
}

func (s *Server) cell(w http.ResponseWriter, r *http.Request) {
	p, id, at, ok := s.request(w, r)
	if !ok {
		return
	}
	col := r.URL.Query().Get("col")
	if !colRe.MatchString(col) {
		WriteError(w, http.StatusBadRequest, "bad_column", "col must be a column from the heat response.")
		return
	}
	axis, ok := s.axisOf(w, r)
	if !ok {
		return
	}
	c, found := s.Source.Cell(p.PartyUUID, id, strings.ToUpper(col), at, axis)
	send(w, c, found)
}

func (s *Server) nextAction(w http.ResponseWriter, r *http.Request) {
	if p, id, at, ok := s.request(w, r); ok {
		n, found := s.Source.NextAction(p.PartyUUID, id, at)
		send(w, n, found)
	}
}

// chain applies the same rule one level down: a requirement is visible when
// its component is.
func (s *Server) chain(w http.ResponseWriter, r *http.Request) {
	p, ok := s.caller(w, r)
	if !ok {
		return
	}
	uuid := r.PathValue("uuid")
	if !uuidRe.MatchString(uuid) {
		notFound(w)
		return
	}
	c, found := s.Source.Chain(p.PartyUUID, uuid)
	send(w, c, found)
}

// export lists a boundary's documents, by slug or SSP UUID, refused the way a
// node is.
func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	p, ok := s.caller(w, r)
	if !ok {
		return
	}
	e, found := s.Source.Export(p.PartyUUID, r.PathValue("boundary"))
	if found && s.Head != nil {
		if h, ok := s.Head(); ok {
			send(w, struct {
				view.Export
				Ledger ledger.Head `json:"ledger"`
			}{e, h}, true)
			return
		}
	}
	send(w, e, found)
}

// document serves a document an export links to, byte for byte, so the
// sha256 the export listed verifies against what arrives. Only documents an
// export lists resolve, and only for a caller who can see their boundary.
func (s *Server) document(w http.ResponseWriter, r *http.Request) {
	p, ok := s.caller(w, r)
	if !ok {
		return
	}
	b, found := s.Source.Document(p.PartyUUID, "/oscal/"+r.PathValue("name"))
	if !found {
		notFound(w)
		return
	}
	w.Header().Set(contentType, mediaJSON)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(b))
}

func (s *Server) notImplemented(w http.ResponseWriter, r *http.Request) {
	WriteError(w, http.StatusNotImplemented, "not_implemented",
		s.NotImplemented+" "+r.Method+" "+r.URL.Path+
			" is in the frozen contract and is implemented by the service, not here.")
}
