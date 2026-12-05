// Package ingest moves documents between a folder and the ledger (#19, P2-4).
//
// Folder records a folder of OSCAL in the ledger: `horizon ingest`, for a set
// that did not come from SPARC (an adopter's own documents, or CI's fixtures).
// Load is the other direction: the documents the ledger holds, read back from
// the folder and checked against the digests it recorded. `horizon serve` and
// `horizon rebuild` read through Load, so nothing they serve comes from a file
// the ledger did not record.
package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"
	"testing/fstest"

	"github.com/risk-sentinel/sparc-horizon/internal/grants"
	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// maxDocument caps one file, as internal/view does.
const maxDocument = 64 << 20

// kinds maps an OSCAL model's root key to the kind the ledger records, in
// sparcpull's vocabulary where it has one.
var kinds = map[string]string{
	"system-security-plan":          "ssp",
	"assessment-plan":               "sap",
	"assessment-results":            "sar",
	"plan-of-action-and-milestones": "poam",
	"component-definition":          "cdef",
	"mapping-collection":            "mapping",
}

// Report says what Folder did.
type Report struct {
	Read, Recorded, Unchanged, Removed, Skipped, Grants int
	Failures                                            []string
}

// ErrFailed reports that Folder recorded what it could and some documents
// failed; Report.Failures says which.
var ErrFailed = errors.New("ingest: some documents were not recorded")

// Folder records every OSCAL document under dir that differs from what the
// ledger holds for its path, and the removal of every document the ledger
// holds that is no longer there.
//
// Grant changes are attributed against the grants the ledger last recorded
// for the SSP (replayed from its grant-changed entries), never against an
// earlier copy of the file, which an edit in place has already overwritten.
// A grant whose party's external-ids changed is not detected here, because
// the ledger does not record external-ids; sparcpull, which keeps the earlier
// copy, does detect it.
//
// NIST: AU-2, AU-3 — every document taken in and every grant change is
// recorded, each document in one transaction with its grants.
func Folder(ctx context.Context, w *ledger.Writer, dir string, log io.Writer) (Report, error) {
	var r Report
	root, err := os.OpenRoot(dir)
	if err != nil {
		return r, fmt.Errorf("ingest: %w", err)
	}
	defer func() { _ = root.Close() }()
	reader := w.Reader()
	held, err := reader.Documents(ctx)
	if err != nil {
		return r, err
	}
	last := map[string]ledger.Received{}
	for _, d := range held {
		last[d.Path] = d
	}

	rec := recorder{w: w, reader: reader, root: root, last: last, seen: map[string]bool{}, report: &r, log: log}
	if err := fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		return rec.visit(ctx, path, d, err)
	}); err != nil {
		return r, fmt.Errorf("ingest: %w", err)
	}
	seen := rec.seen

	// Removal only after a clean read: a folder that could not be walked
	// in full must not look like a folder whose documents were deleted.
	if len(r.Failures) > 0 {
		return r, ErrFailed
	}
	for _, d := range held {
		if seen[d.Path] {
			continue
		}
		entries, err := removalEntries(ctx, reader, d)
		if err != nil {
			return r, err
		}
		if _, err := w.Append(ctx, nil, entries...); err != nil {
			return r, err
		}
		r.Removed++
		r.Grants += len(entries) - 1
		_, _ = fmt.Fprintf(log, "removed %s: no longer in %s\n", d.Path, dir)
	}
	return r, nil
}

// recorder records one folder's documents as Folder walks it.
type recorder struct {
	w      *ledger.Writer
	reader *ledger.Reader
	root   *os.Root
	last   map[string]ledger.Received
	seen   map[string]bool
	report *Report
	log    io.Writer
}

func (rec *recorder) visit(ctx context.Context, path string, d fs.DirEntry, err error) error {
	switch {
	case err != nil:
		return err
	case d.IsDir() && path != "." && strings.HasPrefix(d.Name(), "."):
		return fs.SkipDir
	case d.IsDir() || !strings.HasSuffix(path, ".json"):
		return nil
	}
	if err := rec.record(ctx, path); err != nil {
		rec.report.Failures = append(rec.report.Failures, fmt.Sprintf("%s: %v", path, err))
	}
	return nil
}

// record records one file if it is a model the engine reads and its bytes
// differ from what the ledger last held for its path.
func (rec *recorder) record(ctx context.Context, path string) error {
	b, err := readCapped(rec.root, path)
	if err != nil {
		return err
	}
	kind, uuid := classify(b)
	if kind == "" {
		rec.report.Skipped++
		return nil
	}
	rec.report.Read++
	rec.seen[path] = true
	digest := sha256Hex(b)
	if prev, ok := rec.last[path]; ok && prev.SHA256 == digest {
		rec.report.Unchanged++
		return nil
	}
	entries := []ledger.Entry{{Type: ledger.TypeDocumentReceived, Payload: ledger.Received{
		Path: path, Kind: kind, UUID: uuid, SHA256: digest, Size: int64(len(b)),
	}}}
	if kind == "ssp" {
		g, err := grantEntries(ctx, rec.reader, path, b)
		if err != nil {
			return err
		}
		entries = append(entries, g...)
		rec.report.Grants += len(g)
	}
	if _, err := rec.w.Append(ctx, nil, entries...); err != nil {
		return err
	}
	rec.report.Recorded++
	_, _ = fmt.Fprintf(rec.log, "recorded %s (%s, sha256 %s)\n", path, kind, digest[:12])
	return nil
}

func readCapped(root *os.Root, path string) ([]byte, error) {
	f, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	b, err := io.ReadAll(io.LimitReader(f, maxDocument+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxDocument {
		return nil, fmt.Errorf("over %d bytes", maxDocument)
	}
	return b, nil
}

// classify is a document's kind and document-level uuid, or "" for a file
// that is not one of the models the engine reads (a catalog, a profile, a
// personas file).
func classify(b []byte) (string, string) {
	var doc map[string]json.RawMessage
	if json.Unmarshal(b, &doc) != nil || len(doc) != 1 {
		return "", ""
	}
	for key, body := range doc {
		kind, ok := kinds[key]
		if !ok {
			return "", ""
		}
		var head struct {
			UUID string `json:"uuid"`
		}
		_ = json.Unmarshal(body, &head)
		return kind, head.UUID
	}
	return "", ""
}

func grantEntries(ctx context.Context, r *ledger.Reader, path string, b []byte) ([]ledger.Entry, error) {
	after, err := grants.Read(b)
	if err != nil {
		return nil, fmt.Errorf("its grants cannot be read, so it was not recorded: %w", err)
	}
	before, err := r.Grants(ctx, path)
	if err != nil {
		return nil, err
	}
	was := map[ledger.Grant]bool{}
	for _, g := range before {
		was[g] = true
	}
	var out []ledger.Entry
	now := map[ledger.Grant]bool{}
	for _, g := range after.List() {
		k := ledger.Grant{Role: g.Role, Party: g.Party, Component: g.Component}
		now[k] = true
		if !was[k] {
			out = append(out, grantEntry(path, "added", k, after.Name(g.Party)))
		}
	}
	var removed []ledger.Entry
	for _, g := range before {
		if !now[g] {
			removed = append(removed, grantEntry(path, "removed", g, ""))
		}
	}
	// Removals first, as grants.Diff orders them.
	return append(removed, out...), nil
}

func removalEntries(ctx context.Context, r *ledger.Reader, d ledger.Received) ([]ledger.Entry, error) {
	var out []ledger.Entry
	if d.Kind == "ssp" {
		before, err := r.Grants(ctx, d.Path)
		if err != nil {
			return nil, err
		}
		for _, g := range before {
			out = append(out, grantEntry(d.Path, "removed", g, ""))
		}
	}
	return append(out, ledger.Entry{Type: ledger.TypeDocumentRemoved, Payload: ledger.Removed{Path: d.Path, SHA256: d.SHA256}}), nil
}

func grantEntry(path, op string, g ledger.Grant, name string) ledger.Entry {
	return ledger.Entry{Type: ledger.TypeGrantChanged, Payload: ledger.GrantChanged{
		Path: path, Op: op, Role: g.Role, Party: g.Party, Component: g.Component, Name: name,
	}}
}

// ErrMismatch reports a document whose bytes on disk are not the bytes the
// ledger recorded.
var ErrMismatch = errors.New("ingest: a document differs from what the ledger recorded")

// Load reads the documents the ledger holds from dir, refusing any whose
// bytes do not hash to the digest it recorded, and returns them as a set for
// the engine, with the head they were read at. A file changed since it was
// recorded means someone changed it outside sparcpull or ingest: serving it
// would serve something the ledger cannot account for (SI-7, TM-9).
//
// NIST: SI-7 — what is served is exactly what the ledger recorded.
func Load(ctx context.Context, r *ledger.Reader, dir string) (*view.Set, ledger.Head, error) {
	head, err := r.Head(ctx)
	if err != nil {
		return nil, ledger.Head{}, err
	}
	held, err := r.Documents(ctx)
	if err != nil {
		return nil, ledger.Head{}, err
	}
	// A writer may append between the two reads; the documents must be the
	// ones at the head this returns.
	if again, err := r.Head(ctx); err != nil {
		return nil, ledger.Head{}, err
	} else if again != head {
		return Load(ctx, r, dir)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, ledger.Head{}, fmt.Errorf("ingest: %w", err)
	}
	defer func() { _ = root.Close() }()
	files := fstest.MapFS{}
	var bad []string
	for _, d := range held {
		b, err := readCapped(root, d.Path)
		if err != nil {
			bad = append(bad, fmt.Sprintf("%s (%v)", d.Path, err))
			continue
		}
		if sha256Hex(b) != d.SHA256 {
			bad = append(bad, d.Path)
			continue
		}
		files[d.Path] = &fstest.MapFile{Data: b, Mode: 0o400}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		return nil, head, fmt.Errorf("%w: %s; run `horizon ingest` (or sparcpull) to record the change, or restore the files", ErrMismatch, strings.Join(bad, ", "))
	}
	set, err := view.LoadFS(files)
	if err != nil {
		return nil, head, err
	}
	return set, head, nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
