// Command mockserver serves API v0 over a folder of OSCAL documents.
//
// Point it at the fixture federation or at your own SSP, assessment plan,
// assessment results and POA&M documents, from SPARC or any other OSCAL
// producer: every response is computed from the documents at the horizon the
// request asks for, by internal/view (#120). The goldens in `fixtures/api/` are
// the contract's examples and the regression baseline, not what it reads.
//
// Its handlers are internal/api's, shared with `horizon serve` (#19, P2-4).
//
// # What it does not do
//
// It does not persist anything and has no ledger: the documents are read once
// at startup. It does not authenticate: a header picks the persona. It answers
// the write endpoints with 501 rather than pretending, because a mock that
// accepts an attestation and forgets it is worse than one that refuses.
//
// What it does enforce is the contract's refusal rule: a node outside the
// caller's tree is **404**, indistinguishable from one that does not exist.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/version"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// The names the tests and the rest of this command use, now api's (#19, P2-4).
const (
	personaHeader = api.PersonaHeader
	cspHUD        = api.CSPHUD
	cspAPI        = api.CSPAPI
	cspDemo       = api.CSPDemo
)

// server is the mock: api's handlers over a view computed live from a folder.
type server struct {
	*api.Server
	view *view.View
}

// config is what main reads from flags.
type config struct {
	horizon time.Time
	aliases map[string]tree.Role
}

func main() {
	dir := flag.String("dir", "fixtures", "folder of OSCAL documents to serve")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	static := flag.String("static", "", "directory to serve at / (the HUD, web/dist); off when empty")
	demo := flag.String("demo", "", "directory to serve at /demo/ (the static design demos); off when empty")
	horizon := flag.String("horizon", "", "default horizon, YYYY-MM-DD; today when empty")
	aliases := view.RoleAliases{}
	flag.Var(aliases, "role-alias", "map a document role-id onto a contract role, e.g. owner=system-owner (repeatable)")
	showVersion := flag.Bool("version", false, "print the version, commit and FIPS 140-3 mode, then exit")
	flag.Parse()
	if *showVersion {
		fmt.Print(version.Read("horizon"))
		return
	}

	cfg := config{horizon: today(), aliases: aliases}
	if *horizon != "" {
		t, err := view.ParseHorizon(*horizon, cfg.horizon)
		if err != nil {
			log.Fatalf("mockserver: -horizon: %v", err)
		}
		cfg.horizon = t
	}

	// Read through an os.Root, so nothing under -dir reaches outside it.
	root, err := os.OpenRoot(*dir)
	if err != nil {
		log.Fatalf("mockserver: -dir: %v", err)
	}
	s, err := newServerWith(root.FS(), cfg)
	if err != nil {
		log.Fatalf("mockserver: %v", err)
	}
	if *static != "" {
		if _, err := os.Stat(*static); err != nil {
			log.Fatalf("mockserver: -static: %v", err)
		}
		s.Static = os.DirFS(*static)
		log.Printf("mockserver: serving %s at /", *static)
	}
	if *demo != "" {
		if _, err := os.Stat(*demo); err != nil {
			log.Fatalf("mockserver: -demo: %v", err)
		}
		s.Demo = os.DirFS(*demo)
		log.Printf("mockserver: serving %s at /demo/", *demo)
	}

	log.Printf("mockserver: %s", s.view.Summary())
	for _, p := range s.view.Problems() {
		if p.Kind != "" {
			log.Printf("  problem: %s: %s: %s: %s", p.Path, p.Stage, p.Kind, p.Detail)
		} else {
			log.Printf("  problem: %s: %s: %s", p.Path, p.Stage, p.Detail)
		}
	}
	log.Printf("mockserver: %d personas, default horizon %s, serving %s on http://%s",
		len(s.Personas), s.Horizon.Format(view.DateLayout), *dir, *addr)
	for _, p := range s.Personas {
		log.Printf("  %s %-34s %s", personaHeader+":", p.ID, p.Name)
	}
	if len(s.Personas) == 0 {
		log.Printf("mockserver: no party holds authorizing-official, system-owner or information-system-security-officer; " +
			"map the documents' roles with -role-alias (see docs/testing.md)")
	}
	srv := &http.Server{Addr: *addr, Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

func today() time.Time {
	y, m, d := time.Now().UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// routes is api's router over this server's view.
func (s *server) routes() http.Handler { return s.Handler() }

func newServer(fsys fs.FS) (*server, error) {
	return newServerWith(fsys, config{horizon: today()})
}

func newServerWith(fsys fs.FS, cfg config) (*server, error) {
	set, err := view.LoadFS(fsys)
	if err != nil {
		return nil, fmt.Errorf("reading the documents: %w", err)
	}
	v, err := view.New(set, view.Options{RoleAliases: cfg.aliases})
	if err != nil {
		// Starting anyway would serve a federation of nothing: every node
		// invisible and every response a 404, which is what a working mock
		// with no data looks like.
		return nil, fmt.Errorf("%w (an SSP is required; run `go run ./cmd/genfixtures` for the fixtures)", err)
	}
	s := &server{view: v, Server: &api.Server{
		Source:         v,
		Horizon:        cfg.horizon,
		NotImplemented: "The mock serves the read endpoints.",
	}}

	// A personas file names the callers; without one they come from the
	// documents' role holders.
	if s.Personas, err = readPersonas(fsys); err != nil {
		return nil, err
	}
	if s.Personas == nil {
		s.Personas = v.Personas()
	}
	for _, p := range s.Personas {
		if p.PartyUUID == "" {
			return nil, fmt.Errorf("persona %q has no party-uuid, so it cannot be authorized", p.ID)
		}
		if v.Authorizer().Subtree(p.PartyUUID) == nil {
			return nil, fmt.Errorf("persona %q holds no role anywhere in the documents", p.ID)
		}
	}
	return s, nil
}

func readPersonas(fsys fs.FS) ([]view.Persona, error) {
	for _, name := range []string{"api/personas.json", "personas.json"} {
		b, err := fs.ReadFile(fsys, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var out []view.Persona
		if err := json.Unmarshal(b, &out); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return out, nil
	}
	return nil, nil
}
