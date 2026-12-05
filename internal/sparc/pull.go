package sparc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"

	"github.com/risk-sentinel/sparc-horizon/internal/grants"
	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
)

// Pull's folder is its own: the first run marks it, a later run refuses an
// unmarked folder that holds anything, and a clean run removes the documents
// SPARC no longer lists. Without the mark, pruning could delete a tester's
// own files.
const marker = ".sparcpull"

// logPrefix begins every line Pull logs about a failure.
const logPrefix = "sparcpull:"

func report(w io.Writer, err error) {
	_, _ = fmt.Fprintln(w, logPrefix, err)
}

// Fetcher is what Pull needs from a Client.
type Fetcher interface {
	List(ctx context.Context, k Kind) ([]Document, error)
	Export(ctx context.Context, d Document) (Result, error)
}

// Pull lists and exports every kind into out, logging a line per kind and
// per failure, and returns the process exit code: 0 clean, 1 when anything
// failed (what succeeded is written and nothing is removed), 2 when out is
// not a folder Pull may write.
func Pull(ctx context.Context, c Fetcher, out string, stderr io.Writer) int {
	return PullTo(ctx, c, out, stderr, nil)
}

// PullTo is Pull that also records, in led, every document it writes or
// removes and every grant change, each in the same all-or-nothing step as the
// file it describes. A nil led is Pull.
func PullTo(ctx context.Context, c Fetcher, out string, stderr io.Writer, led *ledger.Writer) int {
	root, err := claim(out)
	if err != nil {
		report(stderr, err)
		return 2
	}
	defer func() { _ = root.Close() }()
	p := &puller{c: c, root: root, log: stderr, written: map[string]bool{}, led: led}
	if led != nil {
		p.ledger = led.Reader()
		defer p.reportHead(ctx)
	}
	defer p.reportGrants()
	for _, k := range Kinds {
		p.kind(ctx, k)
	}
	if len(p.failures) > 0 {
		_, _ = fmt.Fprintf(stderr, "%s %d failure(s); nothing was removed from %s\n", logPrefix, len(p.failures), out)
		return 1
	}
	// An SSP about to be removed takes its grants with it. They are read
	// before anything is removed, so a copy that cannot be read stops the
	// prune rather than letting grants disappear unreported.
	if !p.retire() {
		_, _ = fmt.Fprintf(stderr, "%s nothing was removed from %s\n", logPrefix, out)
		return 1
	}
	removed, err := prune(root, p.written, p.remover(ctx))
	if err != nil {
		report(stderr, err)
		return 1
	}
	for _, r := range removed {
		_, _ = fmt.Fprintf(stderr, "removed %s: SPARC no longer lists it\n", r)
	}
	return 0
}

type puller struct {
	c        Fetcher
	root     *os.Root
	log      io.Writer
	written  map[string]bool
	failures []string
	grants   []grantChange
	// led and ledger are nil unless the pull records to a ledger.
	led    *ledger.Writer
	ledger *ledger.Reader
}

// grantChange is one grant a pull added or removed, and the SSP file it is in.
type grantChange struct {
	file string
	grants.Change
}

func (p *puller) fail(err error) {
	p.failures = append(p.failures, err.Error())
	report(p.log, err)
}

// kind lists one kind and writes each export, recording every failure and
// carrying on, so one bad document does not hide the state of the rest.
func (p *puller) kind(ctx context.Context, k Kind) {
	docs, err := p.c.List(ctx, k)
	if err != nil {
		p.fail(err)
		return
	}
	fetched, unchanged := 0, 0
	for _, d := range docs {
		res, err := p.c.Export(ctx, d)
		if err != nil {
			p.fail(err)
			continue
		}
		name := string(k) + "-" + d.Key() + ".json"
		var changes []grants.Change
		if k == SSP {
			if changes, err = p.grantChanges(name, res.Body); err != nil {
				p.fail(err)
				continue
			}
		}
		if err := p.store(ctx, d, name, res); err != nil {
			p.fail(err)
			continue
		}
		p.written[name] = true
		for _, c := range changes {
			p.grants = append(p.grants, grantChange{file: name, Change: c})
		}
		if res.Unchanged {
			unchanged++
		} else {
			fetched++
		}
	}
	_, _ = fmt.Fprintf(p.log, "%-7s %d listed, %d transferred, %d unchanged (304)\n", k, len(docs), fetched, unchanged)
}

// grantChanges compares the grants in the copy of name already in the folder,
// if any, with those in body. It runs before the copy is replaced, and an
// error leaves the old copy in place: a grant that cannot be compared must not
// pass unreported, and the next run will meet the same refusal until someone
// looks. A folder that has never held the SSP compares against no grants, so
// every grant it declares is reported as added.
func (p *puller) grantChanges(name string, body []byte) ([]grants.Change, error) {
	before, err := p.previousGrants(name)
	if err != nil {
		return nil, err
	}
	after, err := grants.Read(body)
	if err != nil {
		return nil, fmt.Errorf("%s: the export's grants cannot be read, so it was not written: %w", name, err)
	}
	return grants.Diff(before, after), nil
}

func (p *puller) previousGrants(name string) (grants.Set, error) {
	old, err := p.root.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return grants.Set{}, nil
	}
	if err != nil {
		return grants.Set{}, fmt.Errorf("%s: reading the previous copy: %w", name, err)
	}
	set, err := grants.Read(old)
	if err != nil {
		return grants.Set{}, fmt.Errorf("%s: the previous copy's grants cannot be read, so changes to them cannot be reported; remove it to start again: %w", name, err)
	}
	return set, nil
}

// retire records, as removed, the grants of every SSP a clean run is about to
// prune. It reports false, having logged why, if any of them cannot be read.
func (p *puller) retire() bool {
	entries, err := readDir(p.root)
	if err != nil {
		p.fail(err)
		return false
	}
	ok := true
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || p.written[name] || !ours(name) || !strings.HasPrefix(name, string(SSP)+"-") {
			continue
		}
		before, err := p.previousGrants(name)
		if err != nil {
			p.fail(err)
			ok = false
			continue
		}
		for _, c := range grants.Diff(before, grants.Set{}) {
			p.grants = append(p.grants, grantChange{file: name, Change: c})
		}
	}
	return ok
}

// reportGrants logs every grant change apart from the per-kind counts, one
// line each, then a total. It runs whether or not the pull failed: an SSP that
// was replaced changed its grants either way.
func (p *puller) reportGrants() {
	sort.SliceStable(p.grants, func(i, j int) bool { return p.grants[i].file < p.grants[j].file })
	for _, g := range p.grants {
		name := ""
		if g.Name != "" {
			name = fmt.Sprintf(" %q", g.Name)
		}
		at := ""
		if g.Component != "" {
			at = " at component " + g.Component
		}
		_, _ = fmt.Fprintf(p.log, "grant %-7s %s %s %s%s%s\n", g.Op, g.file, g.Role, g.Party, name, at)
	}
	_, _ = fmt.Fprintf(p.log, "%d grant change(s)\n", len(p.grants))
}

// claim makes out sparcpull's folder: created owner-only if missing, marked if
// empty, and refused if it holds anything without the mark. Everything after
// goes through the returned os.Root, so no document name reaches outside out.
func claim(out string) (*os.Root, error) {
	if err := os.MkdirAll(out, 0o700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(out)
	if err != nil {
		return nil, err
	}
	if err := mark(root, out); err != nil {
		_ = root.Close()
		return nil, err
	}
	return root, nil
}

func mark(root *os.Root, out string) error {
	if _, err := root.Stat(marker); err == nil {
		return nil
	}
	entries, err := readDir(root)
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("%s is not empty and was not written by sparcpull; use an empty or new folder", out)
	}
	return root.WriteFile(marker, []byte("written by sparcpull; files here are replaced and removed\n"), 0o600)
}

func readDir(root *os.Root) ([]fs.DirEntry, error) {
	return fs.ReadDir(root.FS(), ".")
}

// prune removes the documents a previous run wrote that this run did not.
// Only names sparcpull itself writes are candidates.
func prune(root *os.Root, keep map[string]bool, remove func(string) error) ([]string, error) {
	entries, err := readDir(root)
	if err != nil {
		return nil, err
	}
	var removed []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || keep[name] || !ours(name) {
			continue
		}
		if err := remove(name); err != nil {
			return removed, err
		}
		removed = append(removed, name)
	}
	sort.Strings(removed)
	return removed, nil
}

func ours(name string) bool {
	if !strings.HasSuffix(name, ".json") {
		return false
	}
	for _, k := range Kinds {
		if strings.HasPrefix(name, string(k)+"-") {
			return true
		}
	}
	return false
}
