// Command horizon is the SPARC Horizon service (#19, P2-4).
//
//	horizon serve   -ledger L -cache C -dir D   answer the API from the ledger
//	horizon rebuild -ledger L -cache C -dir D   recompute every stored answer
//	horizon ingest  -ledger L -dir D            record a folder of OSCAL
//	horizon mock    -dir D                      the no-ledger server
//
// `serve` reads only what the ledger records: each document is read from the
// folder and refused unless its bytes hash to the digest the ledger holds.
// Answers at the horizon buckets come from a cache file of their own, which
// can be deleted at any time; `rebuild` refills it.
//
// No one signs in yet (#191), so `serve` takes the persona header and answers
// on loopback only. It refuses any other address, and refuses to start at
// all with HORIZON_OIDC_ISSUER set, rather than accept a header in place of a
// sign-in it does not have.
//
// A first argument that is a flag runs `mock`, so `horizon -dir …` keeps
// working as it did when this binary was the mock; that form is deprecated.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/api"
	"github.com/risk-sentinel/sparc-horizon/internal/ingest"
	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
	"github.com/risk-sentinel/sparc-horizon/internal/materialise"
	"github.com/risk-sentinel/sparc-horizon/internal/mock"
	"github.com/risk-sentinel/sparc-horizon/internal/version"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

const usage = `usage: horizon <command> [flags]

  serve     answer the API from the ledger (loopback only until sign-in, #191)
  rebuild   recompute every stored answer from the ledger
  ingest    record a folder of OSCAL documents in the ledger
  mock      serve a folder of OSCAL with no ledger

Run "horizon <command> -h" for a command's flags.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		if len(args) > 0 && args[0] != "-version" && args[0] != "--version" {
			_, _ = fmt.Fprintln(stderr, "horizon: running `horizon mock`; give the command explicitly, the flags-only form is deprecated")
		}
		return mock.Main("horizon", args, stdout, stderr)
	}
	switch args[0] {
	case "mock":
		return mock.Main("horizon mock", args[1:], stdout, stderr)
	case "serve":
		return serve(ctx, args[1:], stdout, stderr)
	case "rebuild":
		return rebuild(ctx, args[1:], stdout, stderr)
	case "ingest":
		return ingestCmd(ctx, args[1:], stdout, stderr)
	case "help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	}
	_, _ = fmt.Fprintf(stderr, "horizon: unknown command %q\n\n%s", args[0], usage)
	return 2
}

// store is the flags every ledger command shares.
type store struct {
	ledger, cache, dir, horizon string
	aliases                     view.RoleAliases
	version                     bool
}

func (s *store) flags(fs *flag.FlagSet, cache bool) {
	fs.StringVar(&s.ledger, "ledger", os.Getenv("HORIZON_LEDGER_DSN"), "ledger file (env HORIZON_LEDGER_DSN)")
	fs.StringVar(&s.dir, "dir", os.Getenv("HORIZON_DOCUMENTS_DIR"), "folder the ledger's documents are in (env HORIZON_DOCUMENTS_DIR)")
	if cache {
		fs.StringVar(&s.cache, "cache", os.Getenv("HORIZON_CACHE_DSN"), "cache file for stored answers, never the ledger's (env HORIZON_CACHE_DSN)")
		fs.StringVar(&s.horizon, "horizon", "", "the projection's today, YYYY-MM-DD; today (UTC) when empty")
		s.aliases = view.RoleAliases{}
		fs.Var(s.aliases, "role-alias", "map a document role-id onto a contract role, e.g. owner=system-owner (repeatable)")
	}
	fs.BoolVar(&s.version, "version", false, "print the version, commit and FIPS 140-3 mode, then exit")
}

func (s *store) check(cache bool) error {
	switch {
	case s.ledger == "":
		return errors.New("-ledger is required")
	case s.dir == "":
		return errors.New("-dir is required")
	case cache && s.cache == "":
		return errors.New("-cache is required")
	case cache && s.cache == s.ledger:
		return errors.New("-cache must not be the ledger's file: the ledger is append-only, and the cache is thrown away")
	}
	return nil
}

func today(horizon string) (time.Time, error) {
	y, m, d := time.Now().UTC().Date()
	return view.ParseHorizon(horizon, time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

// parse parses a command's flags: done is true when the command should stop
// with code (help, -version, or a bad flag).
func parse(fs *flag.FlagSet, args []string, s *store, stdout io.Writer) (code int, done bool) {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, true
		}
		return 2, true
	}
	if s.version {
		_, _ = fmt.Fprint(stdout, version.Read("horizon"))
		return 0, true
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(fs.Output(), "%s: unexpected argument %q\n", fs.Name(), fs.Arg(0))
		return 2, true
	}
	return 0, false
}

// complain prints a line under a command's name.
func complain(w io.Writer, cmd string, a ...any) {
	_, _ = fmt.Fprintln(w, append([]any{cmd + ":"}, a...)...)
}

const (
	cmdIngest  = "horizon ingest"
	cmdRebuild = "horizon rebuild"
)

func ingestCmd(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmdIngest, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var s store
	s.flags(fs, false)
	if code, done := parse(fs, args, &s, stdout); done {
		return code
	}
	if err := s.check(false); err != nil {
		complain(stderr, cmdIngest, err)
		return 2
	}
	w, err := ledger.Open(ctx, s.ledger)
	if err != nil {
		complain(stderr, cmdIngest, err)
		return 2
	}
	defer func() { _ = w.Close() }()
	r, err := ingest.Folder(ctx, w, s.dir, stderr)
	for _, f := range r.Failures {
		complain(stderr, cmdIngest, f)
	}
	h, _ := w.Reader().Head(ctx)
	_, _ = fmt.Fprintf(stderr, "%d read, %d recorded, %d unchanged, %d removed, %d grant change(s), %d not OSCAL the engine reads\n",
		r.Read, r.Recorded, r.Unchanged, r.Removed, r.Grants, r.Skipped)
	_, _ = fmt.Fprintf(stderr, "ledger %s at entry %d, head %s\n", h.ID, h.Seq, h.Hash)
	if err != nil {
		complain(stderr, cmdIngest, err)
		return 1
	}
	return 0
}

// loaded is the engine over what the ledger holds.
type loaded struct {
	view *view.View
	head ledger.Head
}

func load(ctx context.Context, r *ledger.Reader, s store) (loaded, error) {
	set, head, err := ingest.Load(ctx, r, s.dir)
	if err != nil {
		return loaded{}, err
	}
	v, err := view.New(set, view.Options{RoleAliases: s.aliases})
	if err != nil {
		return loaded{}, err
	}
	return loaded{view: v, head: head}, nil
}

// open verifies the ledger, reads what it holds, and opens the cache.
func open(ctx context.Context, s store) (*ledger.Reader, loaded, *materialise.SQLite, error) {
	r, err := ledger.OpenReader(ctx, s.ledger)
	if err != nil {
		return nil, loaded{}, nil, err
	}
	fail := func(err error) (*ledger.Reader, loaded, *materialise.SQLite, error) {
		_ = r.Close()
		return nil, loaded{}, nil, err
	}
	if err := r.Verify(ctx); err != nil {
		return fail(err)
	}
	l, err := load(ctx, r, s)
	if err != nil {
		return fail(err)
	}
	cache, err := materialise.OpenSQLite(ctx, s.cache)
	if err != nil {
		return fail(err)
	}
	return r, l, cache, nil
}

func offsets() ([]int, error) {
	v := os.Getenv("HORIZON_BUCKETS")
	if v == "" {
		return nil, nil
	}
	var out []int
	for _, f := range strings.Split(v, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < 0 {
			return nil, fmt.Errorf("HORIZON_BUCKETS: %q is not a number of days", f)
		}
		out = append(out, n)
	}
	return out, nil
}

func rebuild(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmdRebuild, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var s store
	s.flags(fs, true)
	if code, done := parse(fs, args, &s, stdout); done {
		return code
	}
	day, err := today(s.horizon)
	if err == nil {
		err = s.check(true)
	}
	buckets, berr := offsets()
	if err == nil {
		err = berr
	}
	if err != nil {
		complain(stderr, cmdRebuild, err)
		return 2
	}
	r, l, cache, err := open(ctx, s)
	if err != nil {
		complain(stderr, cmdRebuild, err)
		return 1
	}
	defer func() { _ = r.Close(); _ = cache.Close() }()
	m := materialise.New(l.view, cache, materialise.Options{Offsets: buckets, Today: func() time.Time { return day }, Seq: l.head.Seq})
	rep, err := m.Rebuild(ctx)
	if err != nil {
		complain(stderr, cmdRebuild, err)
		return 1
	}
	_, _ = fmt.Fprintf(stderr, "rebuilt %d answers for %d nodes from ledger %s at entry %d, head %s\n",
		rep.Computed, rep.Nodes, l.head.ID, l.head.Seq, l.head.Hash)
	return 0
}

// loopback reports whether addr listens on a loopback address only.
func loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func serve(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("horizon serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var s store
	s.flags(fs, true)
	addr := fs.String("addr", "127.0.0.1:8080", "listen address; loopback only until sign-in (#191)")
	static := fs.String("static", "", "directory to serve at / (the HUD, web/dist); off when empty")
	demo := fs.String("demo", "", "directory to serve at /demo/; off when empty")
	poll := fs.Duration("poll", 30*time.Second, "how often to check the ledger for new entries")
	if code, done := parse(fs, args, &s, stdout); done {
		return code
	}
	logger := log.New(stderr, "horizon serve: ", log.LstdFlags)
	day, err := today(s.horizon)
	if err == nil {
		err = s.check(true)
	}
	buckets, berr := offsets()
	switch {
	case err != nil:
	case berr != nil:
		err = berr
	case os.Getenv("HORIZON_OIDC_ISSUER") != "":
		// IA-2: a configured issuer means sign-in is expected. Accepting the
		// persona header instead would let anyone name themselves.
		err = errors.New("HORIZON_OIDC_ISSUER is set, but sign-in is not implemented yet (#191); refusing to accept the persona header in its place")
	case !loopback(*addr):
		err = fmt.Errorf("-addr %s is not loopback; until sign-in (#191), the persona header is accepted on loopback only", *addr)
	case *poll < time.Second:
		err = errors.New("-poll must be at least 1s")
	}
	if err != nil {
		logger.Print(err)
		return 2
	}

	r, l, cache, err := open(ctx, s)
	if err != nil {
		logger.Print(err)
		return 1
	}
	defer func() { _ = r.Close(); _ = cache.Close() }()
	m := materialise.New(l.view, cache, materialise.Options{
		Offsets: buckets, Today: func() time.Time { return day }, Seq: l.head.Seq, Log: logger.Printf,
	})
	var head atomic.Pointer[ledger.Head]
	head.Store(&l.head)

	srv := &api.Server{
		Source: m, Personas: l.view.Personas(), Horizon: day,
		NotImplemented: "This server answers the read endpoints; writes arrive with attestations (P4).",
		Head:           func() (ledger.Head, bool) { return *head.Load(), true },
	}
	if *static != "" {
		srv.Static = os.DirFS(*static)
	}
	if *demo != "" {
		srv.Demo = os.DirFS(*demo)
	}

	warm := func() {
		rep, err := m.Warm(ctx)
		if err != nil {
			logger.Printf("warming the cache: %v", err)
			return
		}
		logger.Printf("cache: %d nodes, %d answers, %d computed, %d reused", rep.Nodes, rep.Answers, rep.Computed, rep.Reused)
	}
	go warm()
	f := follower{r: r, s: s, m: m, head: &head, every: *poll, logger: logger, warm: warm}
	go f.run(ctx)

	logger.Printf("%s; ledger %s at entry %d; %d personas; on http://%s (loopback only, persona header)",
		l.view.Summary(), l.head.ID, l.head.Seq, len(srv.Personas), *addr)
	for _, p := range srv.Personas {
		logger.Printf("  %s: %-34s %s", api.PersonaHeader, p.ID, p.Name)
	}
	hs := &http.Server{Addr: *addr, Handler: srv.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = hs.Close()
	}()
	if err := hs.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		logger.Print(err)
		return 1
	}
	return 0
}

// follower checks the ledger every interval and, when its head has moved,
// verifies it, reads what it now holds, and swaps the engine. Answers whose
// inputs did not change are still served from the cache; the rest are
// recomputed. A ledger that fails to verify, or a document that does not
// match its digest, keeps the previous engine serving and is logged.
type follower struct {
	r      *ledger.Reader
	s      store
	m      *materialise.Materialiser
	head   *atomic.Pointer[ledger.Head]
	every  time.Duration
	logger *log.Logger
	warm   func()
}

func (f follower) run(ctx context.Context) {
	t := time.NewTicker(f.every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			f.check(ctx)
		}
	}
}

func (f follower) check(ctx context.Context) {
	h, err := f.r.Head(ctx)
	if err != nil || h == *f.head.Load() {
		return
	}
	serving := f.head.Load().Seq
	if err := f.r.Verify(ctx); err != nil {
		f.logger.Printf("ledger moved to entry %d and does not verify; still serving entry %d: %v", h.Seq, serving, err)
		return
	}
	l, err := load(ctx, f.r, f.s)
	if err != nil {
		f.logger.Printf("ledger moved to entry %d; still serving entry %d: %v", h.Seq, serving, err)
		return
	}
	f.m.SetView(l.view, l.head.Seq)
	f.head.Store(&l.head)
	f.logger.Printf("ledger moved to entry %d", l.head.Seq)
	f.warm()
}
