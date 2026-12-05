package materialise

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite" // the pure-Go SQLite driver; no CGO
)

// Key names one stored answer. Node, At and Kind say which; Deps and Engine
// say what it was computed from and by. A stored answer is reused only when
// both still match, so a changed input or a changed engine is a miss, never a
// stale hit.
type Key struct {
	Node   string
	At     string // YYYY-MM-DD
	Kind   string // KindHeat or KindNextAction
	Deps   string // view.DependencyDigest
	Engine string
}

// Store keeps answers. It is a cache: everything in it can be thrown away and
// recomputed from the documents, which is what Rebuild does.
type Store interface {
	// Get returns the body stored for k's node, date and kind, if its Deps
	// and Engine match k's.
	Get(ctx context.Context, k Key) ([]byte, bool, error)
	// Put replaces whatever is stored for k's node, date and kind. seq is
	// the ledger entry the inputs were read at, 0 without a ledger.
	Put(ctx context.Context, k Key, seq int64, body []byte) error
	// Clear removes every answer.
	Clear(ctx context.Context) error
	Close() error
}

type slot struct{ node, at, kind string }

type entry struct {
	deps, engine string
	body         []byte
}

// Memory is a Store held in memory, for the mock and for tests.
type Memory struct {
	mu sync.RWMutex
	m  map[slot]entry
}

// NewMemory returns an empty in-memory store.
func NewMemory() *Memory { return &Memory{m: map[slot]entry{}} }

// Get implements Store.
func (s *Memory) Get(_ context.Context, k Key) ([]byte, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.m[slot{k.Node, k.At, k.Kind}]
	if !ok || e.deps != k.Deps || e.engine != k.Engine {
		return nil, false, nil
	}
	return e.body, true, nil
}

// Put implements Store.
func (s *Memory) Put(_ context.Context, k Key, _ int64, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[slot{k.Node, k.At, k.Kind}] = entry{k.Deps, k.Engine, append([]byte(nil), body...)}
	return nil
}

// Clear implements Store.
func (s *Memory) Clear(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m = map[slot]entry{}
	return nil
}

// Close implements Store.
func (s *Memory) Close() error { return nil }

// SQLite is a Store in a SQLite file of its own, beside the ledger and never
// inside it: the ledger's file stays append-only, and this one can be deleted
// at any time (owner decision, 2026-12-05).
type SQLite struct{ db *sql.DB }

var schema = []string{
	`CREATE TABLE IF NOT EXISTS answers (
		node   TEXT NOT NULL,
		at     TEXT NOT NULL,
		kind   TEXT NOT NULL,
		deps   TEXT NOT NULL,
		engine TEXT NOT NULL,
		ledger INTEGER NOT NULL,
		body   BLOB NOT NULL,
		PRIMARY KEY (node, at, kind)
	) STRICT`,
}

// OpenSQLite opens or creates the cache at path, owner-only.
func OpenSQLite(ctx context.Context, path string) (*SQLite, error) {
	if path == "" {
		return nil, errors.New("materialise: no cache path")
	}
	if err := create(path); err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Opaque: (&url.URL{Path: path}).EscapedPath()}
	q := url.Values{}
	q.Set("mode", "rw")
	q.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, fmt.Errorf("materialise: %w", err)
	}
	db.SetMaxOpenConns(1)
	for _, s := range schema {
		if _, err := db.ExecContext(ctx, s); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("materialise: schema: %w", err)
		}
	}
	return &SQLite{db: db}, nil
}

func create(path string) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("materialise: %w", err)
	}
	defer func() { _ = root.Close() }()
	f, err := root.OpenFile(filepath.Base(path), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("materialise: %w", err)
	}
	return f.Close()
}

// Get implements Store.
func (s *SQLite) Get(ctx context.Context, k Key) ([]byte, bool, error) {
	var body []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT body FROM answers WHERE node = ? AND at = ? AND kind = ? AND deps = ? AND engine = ?`,
		k.Node, k.At, k.Kind, k.Deps, k.Engine).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("materialise: %w", err)
	}
	return body, true, nil
}

// Put implements Store.
func (s *SQLite) Put(ctx context.Context, k Key, seq int64, body []byte) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO answers (node, at, kind, deps, engine, ledger, body) VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (node, at, kind) DO UPDATE SET
		   deps = excluded.deps, engine = excluded.engine, ledger = excluded.ledger, body = excluded.body`,
		k.Node, k.At, k.Kind, k.Deps, k.Engine, seq, body)
	if err != nil {
		return fmt.Errorf("materialise: %w", err)
	}
	return nil
}

// Clear implements Store.
func (s *SQLite) Clear(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM answers`); err != nil {
		return fmt.Errorf("materialise: %w", err)
	}
	return nil
}

// Close implements Store.
func (s *SQLite) Close() error { return s.db.Close() }
