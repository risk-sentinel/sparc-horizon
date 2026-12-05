// Package ledger is Horizon's append-only, hash-chained record of what it
// took in and what changed: every document received, every role grant added
// or removed. It is what P2-4's materialisation and `horizon rebuild` replay
// (docs/05-projection-engine.md).
//
// # The chain
//
// Each entry is the JCS (RFC 8785) form of
//
//	{"at": …, "payload": …, "prev": …, "seq": …, "type": …}
//
// and its hash is the hex SHA-256 of those bytes. prev is the previous
// entry's hash, or 64 zeros for the first, so changing, removing or
// reordering any entry breaks every hash after it. Verify recomputes them all.
//
// A chain proves order, not truth: whoever holds the file could rewrite it
// wholesale and publish a consistent new head. That is TM-4, and it is closed
// by anchoring the head somewhere the writer does not control
// (risk-sentinel/sparc#1435), not by anything in this package.
//
// # Append-only, twice
//
// The Go API has no way to change or remove an entry, and the database
// refuses one as well: triggers abort any UPDATE or DELETE, and an INSERT
// whose seq or prev does not continue the chain. The triggers stop this
// program's own mistakes. They do not stop someone who holds the file, who
// can drop them; Verify and the anchor are for that.
//
// # Writer and Reader (TM-2)
//
// Open returns a *Writer, the only type that can append. Writer.Reader and
// OpenReader return a *Reader, which has no method that writes and no way to
// reach a Writer or the database. What-if overlays are handed a Reader, so an
// overlay that tried to append would not compile; a test holds that line.
package ledger

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite" // the pure-Go SQLite driver; no CGO
)

// SchemaVersion is the schema this package writes and reads.
const SchemaVersion = 1

// Genesis is the prev of the first entry.
var Genesis = strings.Repeat("0", sha256.Size*2)

// ErrBroken reports a ledger whose chain does not verify.
var ErrBroken = errors.New("ledger: chain does not verify")

// ErrType reports an entry of a type this version does not write.
var ErrType = errors.New("ledger: unknown entry type")

// The DDL is idempotent, so a migration interrupted part way is re-run
// rather than repaired (docs/dev/issue_rules.md). STRICT makes SQLite refuse
// a value of the wrong type instead of storing it.
var schema = []string{
	`CREATE TABLE IF NOT EXISTS meta (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	) STRICT`,
	`CREATE TABLE IF NOT EXISTS events (
		seq     INTEGER PRIMARY KEY,
		prev    TEXT NOT NULL,
		hash    TEXT NOT NULL UNIQUE,
		at      TEXT NOT NULL,
		type    TEXT NOT NULL,
		payload TEXT NOT NULL
	) STRICT`,
	`CREATE TRIGGER IF NOT EXISTS events_no_update BEFORE UPDATE ON events
		BEGIN SELECT RAISE(ABORT, 'ledger: entries are append-only'); END`,
	`CREATE TRIGGER IF NOT EXISTS events_no_delete BEFORE DELETE ON events
		BEGIN SELECT RAISE(ABORT, 'ledger: entries are append-only'); END`,
	`CREATE TRIGGER IF NOT EXISTS events_chain BEFORE INSERT ON events
		WHEN NEW.seq IS NOT (SELECT COALESCE(MAX(seq), 0) + 1 FROM events)
		  OR NEW.prev IS NOT COALESCE((SELECT hash FROM events ORDER BY seq DESC LIMIT 1), '` + strings.Repeat("0", 64) + `')
		BEGIN SELECT RAISE(ABORT, 'ledger: an entry must continue the chain'); END`,
	`CREATE TRIGGER IF NOT EXISTS meta_no_update BEFORE UPDATE ON meta
		BEGIN SELECT RAISE(ABORT, 'ledger: metadata is fixed at creation'); END`,
	`CREATE TRIGGER IF NOT EXISTS meta_no_delete BEFORE DELETE ON meta
		BEGIN SELECT RAISE(ABORT, 'ledger: metadata is fixed at creation'); END`,
}

// Event is one ledger entry as stored.
type Event struct {
	Seq     int64           `json:"seq"`
	Prev    string          `json:"prev"`
	Hash    string          `json:"hash"`
	At      string          `json:"at"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Head is the last entry's position and hash: what an export states and what
// the anchor stores. An empty ledger's head is seq 0 and Genesis.
type Head struct {
	ID   string `json:"ledger-id"`
	Seq  int64  `json:"seq"`
	Hash string `json:"hash"`
}

// Entry is what a caller appends: a type and a payload that marshals to JSON
// with no fractional numbers.
type Entry struct {
	Type    string
	Payload any
}

// Reader reads and verifies a ledger. It cannot append.
type Reader struct {
	db    *sql.DB
	owned bool
}

// Writer appends to a ledger. Only Open makes one.
type Writer struct {
	r   *Reader
	now func() time.Time
}

func dsn(path, mode string) (string, error) {
	if path == "" {
		return "", errors.New("ledger: no path")
	}
	u := url.URL{Scheme: "file", Opaque: (&url.URL{Path: path}).EscapedPath()}
	q := url.Values{}
	q.Set("mode", mode)
	q.Add("_pragma", "busy_timeout(5000)")
	if mode != "ro" {
		q.Set("_txlock", "immediate")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// Open opens the ledger at path for appending, creating it owner-only if it
// does not exist. It verifies the whole chain first and refuses a broken one:
// appending to it would extend a chain nobody can trust.
func Open(ctx context.Context, path string) (*Writer, error) {
	if err := create(path); err != nil {
		return nil, err
	}
	src, err := dsn(path, "rw")
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", src)
	if err != nil {
		return nil, fmt.Errorf("ledger: %w", err)
	}
	// One connection: one writer, and transactions that see their own work.
	db.SetMaxOpenConns(1)
	r := &Reader{db: db, owned: true}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := r.Verify(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Writer{r: r, now: time.Now}, nil
}

// create makes the ledger file owner-only if it does not exist, so SQLite
// never creates it with the process umask. It goes through an os.Root on the
// file's folder, so the name cannot climb out of it.
func create(path string) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	defer func() { _ = root.Close() }()
	f, err := root.OpenFile(filepath.Base(path), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	return nil
}

// OpenReader opens an existing ledger read-only.
func OpenReader(ctx context.Context, path string) (*Reader, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("ledger: %w", err)
	}
	src, err := dsn(path, "ro")
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", src)
	if err != nil {
		return nil, fmt.Errorf("ledger: %w", err)
	}
	r := &Reader{db: db, owned: true}
	if err := r.checkVersion(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return r, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, s := range schema {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("ledger: schema: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO meta (key, value) VALUES ('schema-version', ?), ('ledger-id', ?)`,
		strconv.Itoa(SchemaVersion), uuid.NewString()); err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	return (&Reader{db: db}).checkVersion(ctx)
}

func (r *Reader) meta(ctx context.Context, key string) (string, error) {
	var v string
	err := r.db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, key).Scan(&v)
	if err != nil {
		return "", fmt.Errorf("ledger: reading %s: %w", key, err)
	}
	return v, nil
}

func (r *Reader) checkVersion(ctx context.Context) error {
	v, err := r.meta(ctx, "schema-version")
	if err != nil {
		return err
	}
	if v != strconv.Itoa(SchemaVersion) {
		return fmt.Errorf("ledger: schema version %s, this build reads %d", v, SchemaVersion)
	}
	return nil
}

// Reader returns a read-only view of the same ledger. Closing it does not
// close the Writer.
func (w *Writer) Reader() *Reader { return &Reader{db: w.r.db} }

// Close closes the ledger.
func (w *Writer) Close() error { return w.r.db.Close() }

// Close closes a Reader from OpenReader. On a Reader from Writer.Reader it
// does nothing.
func (r *Reader) Close() error {
	if !r.owned {
		return nil
	}
	return r.db.Close()
}

// Append adds entries, in order, in one transaction, and returns them as
// stored. If commit is not nil it runs after the entries are inserted and
// before the transaction commits, and an error from it appends nothing: the
// caller does the work the entries describe (writing a file) inside the same
// all-or-nothing step.
//
// NIST: AU-2, AU-3 — each event Horizon takes in is recorded, with its time
// and its place in the chain.
func (w *Writer) Append(ctx context.Context, commit func() error, entries ...Entry) ([]Event, error) {
	tx, err := w.r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("ledger: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	head, err := headOf(ctx, tx)
	if err != nil {
		return nil, err
	}
	at := w.now().UTC().Format(time.RFC3339Nano)
	out := make([]Event, 0, len(entries))
	for _, e := range entries {
		ev, err := seal(head.Seq+1, head.Hash, at, e)
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO events (seq, prev, hash, at, type, payload) VALUES (?, ?, ?, ?, ?, ?)`,
			ev.Seq, ev.Prev, ev.Hash, ev.At, ev.Type, string(ev.Payload)); err != nil {
			return nil, fmt.Errorf("ledger: %w", err)
		}
		head.Seq, head.Hash = ev.Seq, ev.Hash
		out = append(out, ev)
	}
	if commit != nil {
		if err := commit(); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("ledger: %w", err)
	}
	return out, nil
}

// seal canonicalises an entry and computes its hash.
func seal(seq int64, prev, at string, e Entry) (Event, error) {
	if !knownTypes[e.Type] {
		return Event{}, fmt.Errorf("%w: %q", ErrType, e.Type)
	}
	raw, err := json.Marshal(e.Payload)
	if err != nil {
		return Event{}, fmt.Errorf("ledger: %s payload: %w", e.Type, err)
	}
	payload, err := Canonical(raw)
	if err != nil {
		return Event{}, fmt.Errorf("ledger: %s payload: %w", e.Type, err)
	}
	ev := Event{Seq: seq, Prev: prev, At: at, Type: e.Type, Payload: payload}
	ev.Hash, err = hashOf(ev)
	return ev, err
}

// hashOf is the hex SHA-256 of an entry's canonical form, Hash excluded.
func hashOf(ev Event) (string, error) {
	raw, err := json.Marshal(struct {
		At      string          `json:"at"`
		Payload json.RawMessage `json:"payload"`
		Prev    string          `json:"prev"`
		Seq     int64           `json:"seq"`
		Type    string          `json:"type"`
	}{ev.At, ev.Payload, ev.Prev, ev.Seq, ev.Type})
	if err != nil {
		return "", fmt.Errorf("ledger: %w", err)
	}
	c, err := Canonical(raw)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(c)
	return hex.EncodeToString(sum[:]), nil
}

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func headOf(ctx context.Context, q querier) (Head, error) {
	h := Head{Hash: Genesis}
	err := q.QueryRowContext(ctx, `SELECT seq, hash FROM events ORDER BY seq DESC LIMIT 1`).Scan(&h.Seq, &h.Hash)
	if errors.Is(err, sql.ErrNoRows) {
		return h, nil
	}
	if err != nil {
		return Head{}, fmt.Errorf("ledger: %w", err)
	}
	return h, nil
}

// Head returns the ledger's id and its last entry's position and hash.
func (r *Reader) Head(ctx context.Context) (Head, error) {
	h, err := headOf(ctx, r.db)
	if err != nil {
		return Head{}, err
	}
	h.ID, err = r.meta(ctx, "ledger-id")
	return h, err
}

// Events calls fn with each entry in order, stopping at the first error.
func (r *Reader) Events(ctx context.Context, fn func(Event) error) error {
	rows, err := r.db.QueryContext(ctx, `SELECT seq, prev, hash, at, type, payload FROM events ORDER BY seq`)
	if err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var ev Event
		var payload string
		if err := rows.Scan(&ev.Seq, &ev.Prev, &ev.Hash, &ev.At, &ev.Type, &payload); err != nil {
			return fmt.Errorf("ledger: %w", err)
		}
		ev.Payload = json.RawMessage(payload)
		if err := fn(ev); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("ledger: %w", err)
	}
	return nil
}

// Verify recomputes every entry's hash and link, and reports the first entry
// that does not hold, wrapped in ErrBroken. A stored payload that is not
// already canonical also fails: it would hash differently once re-read.
//
// NIST: AU-9 — an edited, removed or reordered entry is detected, not trusted.
func (r *Reader) Verify(ctx context.Context) error {
	want := Head{Hash: Genesis}
	return r.Events(ctx, func(ev Event) error {
		switch {
		case ev.Seq != want.Seq+1:
			return fmt.Errorf("%w: entry %d follows %d", ErrBroken, ev.Seq, want.Seq)
		case ev.Prev != want.Hash:
			return fmt.Errorf("%w: entry %d does not link to entry %d", ErrBroken, ev.Seq, want.Seq)
		}
		c, err := Canonical(ev.Payload)
		if err != nil || string(c) != string(ev.Payload) {
			return fmt.Errorf("%w: entry %d's payload is not canonical", ErrBroken, ev.Seq)
		}
		h, err := hashOf(ev)
		if err != nil {
			return err
		}
		if h != ev.Hash {
			return fmt.Errorf("%w: entry %d's hash does not match its content", ErrBroken, ev.Seq)
		}
		want.Seq, want.Hash = ev.Seq, ev.Hash
		return nil
	})
}

// LastDigest returns the digest the ledger last recorded for the document at
// path, and false if it has recorded none or last recorded its removal.
func (r *Reader) LastDigest(ctx context.Context, path string) (string, bool, error) {
	var typ, digest string
	err := r.db.QueryRowContext(ctx,
		`SELECT type, json_extract(payload, '$.sha256') FROM events
		 WHERE type IN (?, ?) AND json_extract(payload, '$.path') = ?
		 ORDER BY seq DESC LIMIT 1`,
		TypeDocumentReceived, TypeDocumentRemoved, path).Scan(&typ, &digest)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("ledger: %w", err)
	}
	if typ == TypeDocumentRemoved {
		return "", false, nil
	}
	return digest, true, nil
}
