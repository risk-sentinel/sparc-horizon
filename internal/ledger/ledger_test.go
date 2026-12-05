package ledger

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fixed = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

func open(t *testing.T) (*Writer, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ledger.db")
	w, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	w.now = func() time.Time { return fixed }
	t.Cleanup(func() { _ = w.Close() })
	return w, path
}

func received(path, digest string) Entry {
	return Entry{Type: TypeDocumentReceived, Payload: Received{Path: path, Kind: "ssp", SPARCID: "a", SHA256: digest, Size: 3}}
}

// raw opens the file with no ledger code in the way, as someone holding it
// would.
func raw(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// The hash is pinned to an independent computation over the documented form,
// so a change to the entry's shape cannot pass by changing both sides.
func TestTheFirstEntryHashesTheDocumentedForm(t *testing.T) {
	w, _ := open(t)
	evs, err := w.Append(context.Background(), nil, received("ssp-a.json", "ab"))
	if err != nil {
		t.Fatal(err)
	}
	form := `{"at":"2026-12-05T12:00:00Z","payload":{"kind":"ssp","path":"ssp-a.json","sha256":"ab","size":3,"sparc-id":"a"},` +
		`"prev":"` + Genesis + `","seq":1,"type":"document-received"}`
	sum := sha256.Sum256([]byte(form))
	if got, want := evs[0].Hash, hex.EncodeToString(sum[:]); got != want {
		t.Errorf("hash %s, want %s over\n%s", got, want, form)
	}
}

func TestAppendChainsAndAReopenedLedgerVerifies(t *testing.T) {
	w, path := open(t)
	ctx := context.Background()
	first, err := w.Append(ctx, nil, received("ssp-a.json", "01"), received("ssp-b.json", "02"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := w.Append(ctx, nil, Entry{Type: TypeGrantChanged, Payload: GrantChanged{Path: "ssp-a.json", Op: "added", Role: "system-owner", Party: "p"}})
	if err != nil {
		t.Fatal(err)
	}
	if first[1].Prev != first[0].Hash || second[0].Prev != first[1].Hash || second[0].Seq != 3 {
		t.Fatalf("entries do not chain: %+v %+v", first, second)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	r, err := OpenReader(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	if err := r.Verify(ctx); err != nil {
		t.Fatal(err)
	}
	h, err := r.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if h.Seq != 3 || h.Hash != second[0].Hash || h.ID == "" {
		t.Errorf("head %+v", h)
	}
}

func TestTheFileIsOwnerOnly(t *testing.T) {
	_, path := open(t)
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("mode %o, want 600", perm)
	}
}

func TestTheDatabaseRefusesAnEditOrADeletion(t *testing.T) {
	w, path := open(t)
	if _, err := w.Append(context.Background(), nil, received("ssp-a.json", "01")); err != nil {
		t.Fatal(err)
	}
	db := raw(t, path)
	for _, stmt := range []string{
		`UPDATE events SET payload = '{}' WHERE seq = 1`,
		`DELETE FROM events`,
		`INSERT INTO events (seq, prev, hash, at, type, payload) VALUES (5, 'x', 'y', 'z', 't', '{}')`,
		`INSERT INTO events (seq, prev, hash, at, type, payload) VALUES (2, 'not-the-head', 'y', 'z', 't', '{}')`,
		`UPDATE meta SET value = 'other' WHERE key = 'ledger-id'`,
		`DELETE FROM meta`,
	} {
		if _, err := db.ExecContext(t.Context(), stmt); err == nil {
			t.Errorf("the database accepted %s", stmt)
		}
	}
}

// Someone holding the file can drop the triggers. Verify, and so Open, still
// catch the edit, and name the entry.
func TestAnEditBehindTheTriggersFailsVerification(t *testing.T) {
	w, path := open(t)
	ctx := context.Background()
	if _, err := w.Append(ctx, nil, received("ssp-a.json", "01"), received("ssp-b.json", "02")); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	db := raw(t, path)
	for _, stmt := range []string{
		`DROP TRIGGER events_no_update`,
		`UPDATE events SET payload = replace(payload, '"02"', '"03"') WHERE seq = 2`,
	} {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			t.Fatal(err)
		}
	}
	_, err := Open(ctx, path)
	if !errors.Is(err, ErrBroken) || !strings.Contains(err.Error(), "entry 2") {
		t.Errorf("Open: want ErrBroken naming entry 2, got %v", err)
	}
}

func TestATruncatedChainFailsVerification(t *testing.T) {
	w, path := open(t)
	ctx := context.Background()
	if _, err := w.Append(ctx, nil, received("ssp-a.json", "01"), received("ssp-b.json", "02")); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	db := raw(t, path)
	for _, stmt := range []string{`DROP TRIGGER events_no_delete`, `DELETE FROM events WHERE seq = 1`} {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Open(ctx, path); !errors.Is(err, ErrBroken) {
		t.Errorf("want ErrBroken, got %v", err)
	}
}

func TestAppendRefusesWhatItCannotRecordFaithfully(t *testing.T) {
	w, _ := open(t)
	ctx := context.Background()
	for name, e := range map[string]Entry{
		"an unknown type":           {Type: "attestation", Payload: map[string]string{}},
		"the reserved anchor type":  {Type: "anchored", Payload: map[string]string{}},
		"a fractional number":       {Type: TypeDocumentReceived, Payload: map[string]float64{"size": 1.5}},
		"a payload that won't JSON": {Type: TypeDocumentReceived, Payload: make(chan int)},
	} {
		if _, err := w.Append(ctx, nil, received("ok.json", "01"), e); err == nil {
			t.Errorf("%s was appended", name)
		}
	}
	if h, _ := w.Reader().Head(ctx); h.Seq != 0 {
		t.Errorf("a refused batch left %d entries; it must append none", h.Seq)
	}
}

func TestAFailedCommitStepAppendsNothing(t *testing.T) {
	w, _ := open(t)
	ctx := context.Background()
	boom := errors.New("write failed")
	if _, err := w.Append(ctx, func() error { return boom }, received("ssp-a.json", "01")); !errors.Is(err, boom) {
		t.Fatalf("want the commit step's error, got %v", err)
	}
	if h, _ := w.Reader().Head(ctx); h.Seq != 0 || h.Hash != Genesis {
		t.Errorf("head %+v after a failed commit step", h)
	}
}

func TestLastDigestFollowsReceiptAndRemoval(t *testing.T) {
	w, _ := open(t)
	ctx := context.Background()
	r := w.Reader()
	check := func(wantDigest string, wantOK bool) {
		t.Helper()
		d, ok, err := r.LastDigest(ctx, "ssp-a.json")
		if err != nil || d != wantDigest || ok != wantOK {
			t.Errorf("LastDigest = %q, %v, %v; want %q, %v", d, ok, err, wantDigest, wantOK)
		}
	}
	check("", false)
	steps := []struct {
		e      Entry
		digest string
		ok     bool
	}{
		{received("ssp-a.json", "01"), "01", true},
		{received("ssp-b.json", "09"), "01", true},
		{received("ssp-a.json", "02"), "02", true},
		{Entry{Type: TypeDocumentRemoved, Payload: Removed{Path: "ssp-a.json", SHA256: "02"}}, "", false},
		{received("ssp-a.json", "03"), "03", true},
	}
	for _, s := range steps {
		if _, err := w.Append(ctx, nil, s.e); err != nil {
			t.Fatal(err)
		}
		check(s.digest, s.ok)
	}
}

func TestALedgerFromAnotherSchemaIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.db")
	db := raw(t, path)
	for _, stmt := range []string{
		`CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL) STRICT`,
		`INSERT INTO meta VALUES ('schema-version', '2'), ('ledger-id', 'x')`,
	} {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()
	if _, err := Open(context.Background(), path); err == nil || !strings.Contains(err.Error(), "schema version 2") {
		t.Errorf("want a schema-version refusal, got %v", err)
	}
	if _, err := OpenReader(context.Background(), path); err == nil {
		t.Error("OpenReader accepted another schema")
	}
}

func TestOpenReaderNeedsAnExistingLedger(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.db")
	if _, err := OpenReader(context.Background(), path); err == nil {
		t.Fatal("OpenReader created or accepted a missing ledger")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("OpenReader left a file behind: %v", err)
	}
}

func TestAReaderFromAWriterDoesNotCloseIt(t *testing.T) {
	w, _ := open(t)
	if err := w.Reader().Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Append(context.Background(), nil, received("ssp-a.json", "01")); err != nil {
		t.Errorf("the Writer stopped working after its Reader closed: %v", err)
	}
}
