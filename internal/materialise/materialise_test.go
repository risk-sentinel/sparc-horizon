package materialise

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// The fixtures' horizon, as cmd/mockserver's tests use it.
var fixtureToday = time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)

// fixtures reads the fixture federation into memory, so a test can edit a
// document and build a second view.
func fixtures(t *testing.T) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	err := fs.WalkDir(os.DirFS("../../fixtures"), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(os.DirFS("../../fixtures"), p)
		if err != nil {
			return err
		}
		out[p] = &fstest.MapFile{Data: b}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func viewOf(t *testing.T, fsys fs.FS) *view.View {
	t.Helper()
	set, err := view.LoadFS(fsys)
	if err != nil {
		t.Fatal(err)
	}
	v, err := view.New(set, view.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func newMat(v *view.View, s Store) *Materialiser {
	return New(v, s, Options{Today: func() time.Time { return fixtureToday }, Engine: "test"})
}

func encode(t *testing.T, x any) string {
	t.Helper()
	var b bytes.Buffer
	if err := json.NewEncoder(&b).Encode(x); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// everyone is a persona per role holder, which reaches every fixture
// boundary, plus a party that holds nothing.
func everyone(v *view.View) []string {
	var out []string
	for _, p := range v.Personas() {
		out = append(out, p.PartyUUID)
	}
	return append(out, "00000000-0000-5000-8000-000000000000")
}

// The invariant: a stored answer is the live answer, byte for byte, for every
// caller, node and bucket, whether it was just computed or read back. And the
// refusal rule is never cached: a caller who cannot see a node is refused
// even when its answer is stored.
func TestStoredEqualsLive(t *testing.T) {
	v := viewOf(t, fixtures(t))
	sqlite, err := OpenSQLite(context.Background(), filepath.Join(t.TempDir(), "cache.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlite.Close() }()

	for name, store := range map[string]Store{"memory": NewMemory(), "sqlite": sqlite} {
		t.Run(name, func(t *testing.T) {
			m := newMat(v, store)
			compared, refused := 0, 0
			for pass := range 2 { // computed on the first pass, read back on the second
				for _, node := range v.MaterialisableNodes() {
					for _, at := range m.Buckets(node) {
						for _, party := range everyone(v) {
							for _, axis := range view.Axes {
								gh, gok := m.Heat(party, node, at, axis)
								wh, wok := v.Heat(party, node, at, axis)
								gn, gnok := m.NextAction(party, node, at)
								wn, wnok := v.NextAction(party, node, at)
								if gok != wok || gnok != wnok {
									t.Fatalf("pass %d %s %s %s: visible %v/%v, live %v/%v", pass, node, at.Format(view.DateLayout), axis, gok, gnok, wok, wnok)
								}
								if !wok {
									refused++
									continue
								}
								if encode(t, gh) != encode(t, wh) || encode(t, gn) != encode(t, wn) {
									t.Fatalf("pass %d %s %s %s: stored answer differs from live", pass, node, at.Format(view.DateLayout), axis)
								}
								compared++
							}
						}
					}
				}
			}
			if compared == 0 || refused == 0 {
				t.Fatalf("compared %d, refused %d: both must be non-zero to mean anything", compared, refused)
			}
		})
	}
}

// A date that is not a bucket is computed live, and still checked.
func TestADateOffTheBucketsIsLive(t *testing.T) {
	v := viewOf(t, fixtures(t))
	store := NewMemory()
	m := newMat(v, store)
	node := v.MaterialisableNodes()[0]
	off := fixtureToday.AddDate(0, 0, 3)
	if slices.ContainsFunc(m.Buckets(node), off.Equal) {
		t.Fatal("premise: +3 is not a bucket")
	}
	party := ""
	for _, p := range v.Personas() {
		if v.Visible(p.PartyUUID, node) {
			party = p.PartyUUID
		}
	}
	if party == "" {
		t.Fatal("premise: no persona sees the first node")
	}
	got, ok := m.Heat(party, node, off, view.AxisNIST)
	want, _ := v.Heat(party, node, off, view.AxisNIST)
	if !ok || encode(t, got) != encode(t, want) {
		t.Fatal("an off-bucket date did not answer as live")
	}
	if len(store.m) != 0 {
		t.Errorf("an off-bucket answer was stored: %d entries", len(store.m))
	}
}

// names maps the fixture nodes' names to their ids.
func names(v *view.View) map[string]string {
	out := map[string]string{}
	var walk func(n *tree.Node)
	walk = func(n *tree.Node) {
		out[n.Name] = n.ID
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(v.Tree().Root)
	return out
}

func nodeNames(v *view.View, ids []string) []string {
	byID := map[string]string{}
	for name, id := range names(v) {
		byID[id] = name
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, byID[id])
	}
	slices.Sort(out)
	return out
}

// After a document changes, Warm recomputes exactly the nodes whose answers
// depend on it: its boundary and that boundary's organization, and, for a
// provider, every boundary inheriting from it and their organizations,
// across organizations. Nothing else.
func TestOnlyWhatAChangeReachesIsRecomputed(t *testing.T) {
	ctx := context.Background()
	base := fixtures(t)
	v := viewOf(t, base)
	m := newMat(v, NewMemory())
	first, err := m.Warm(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if first.Computed != first.Answers || first.Nodes != 11 {
		t.Fatalf("a cold warm should compute all 11 nodes' answers: %+v", first)
	}
	if again, _ := m.Warm(ctx); again.Computed != 0 || again.Reused != first.Answers {
		t.Fatalf("an unchanged warm recomputed: %+v", again)
	}

	all := nodeNames(v, v.MaterialisableNodes())
	for _, c := range []struct {
		doc  string
		want []string
	}{
		{"oscal/ar-bgm-grants.json", lineOf(t, v, "Grants Platform")},
		// Its sibling, Identity Services, inherits nothing from it, so it
		// is not recomputed although it shares the organization.
		{"oscal/ar-ods-portal.json", lineOf(t, v, "Public Portal")},
		// Every boundary inherits from Identity Services, in every
		// organization, so a change to its results reaches all of them.
		{"oscal/ar-ods-identity.json", all},
	} {
		t.Run(c.doc, func(t *testing.T) {
			edited := fstest.MapFS{}
			for p, f := range base {
				edited[p] = f
			}
			// A byte appended: the document reads the same, and its digest
			// does not. Invalidation is by digest, so this is enough.
			edited[c.doc] = &fstest.MapFile{Data: append(append([]byte(nil), base[c.doc].Data...), '\n')}
			nv := viewOf(t, edited)
			m := newMat(v, NewMemory())
			if _, err := m.Warm(ctx); err != nil {
				t.Fatal(err)
			}
			m.SetView(nv, 0)
			r, err := m.Warm(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if got := nodeNames(nv, r.Recomputed); !slices.Equal(got, c.want) {
				t.Errorf("recomputed %v, want %v", got, c.want)
			}
		})
	}
}

// lineOf is a boundary and the organization above it, sorted.
func lineOf(t *testing.T, v *view.View, boundary string) []string {
	t.Helper()
	var out []string
	var walk func(n, parent *tree.Node)
	walk = func(n, parent *tree.Node) {
		if n.NodeType == tree.Boundary && n.Name == boundary {
			out = []string{n.Name, parent.Name}
		}
		for _, c := range n.Children {
			walk(c, n)
		}
	}
	walk(v.Tree().Root, nil)
	if out == nil {
		t.Fatalf("no boundary named %q", boundary)
	}
	slices.Sort(out)
	return out
}

// A change that alters an answer is served altered at once: the stored
// answer from before is a miss, not a stale hit.
func TestAnEditIsServedAfterSetView(t *testing.T) {
	base := fixtures(t)
	v := viewOf(t, base)
	m := newMat(v, NewMemory())
	if _, err := m.Warm(context.Background()); err != nil {
		t.Fatal(err)
	}
	doc := "oscal/ar-bgm-grants.json"
	edited := fstest.MapFS{}
	for p, f := range base {
		edited[p] = f
	}
	edited[doc] = &fstest.MapFile{Data: bytes.ReplaceAll(base[doc].Data, []byte(`"state": "satisfied"`), []byte(`"state": "not-satisfied"`))}
	nv := viewOf(t, edited)
	m.SetView(nv, 1)

	changed := 0
	for _, node := range nv.MaterialisableNodes() {
		for _, at := range m.Buckets(node) {
			for _, party := range everyone(nv) {
				got, ok := m.Heat(party, node, at, view.AxisNIST)
				want, wok := nv.Heat(party, node, at, view.AxisNIST)
				if ok != wok || (ok && encode(t, got) != encode(t, want)) {
					t.Fatalf("%s %s: served a stale answer after the edit", node, at.Format(view.DateLayout))
				}
				if old, _ := v.Heat(party, node, at, view.AxisNIST); ok && encode(t, old) != encode(t, got) {
					changed++
				}
			}
		}
	}
	if changed == 0 {
		t.Fatal("premise: the edit changed no answer, so this proves nothing")
	}
}

// Rebuild is idempotent, and agrees with the incremental path.
func TestRebuildAgreesWithIncremental(t *testing.T) {
	ctx := context.Background()
	v := viewOf(t, fixtures(t))
	inc, reb := NewMemory(), NewMemory()
	if _, err := newMat(v, inc).Warm(ctx); err != nil {
		t.Fatal(err)
	}
	m := newMat(v, reb)
	for range 2 {
		r, err := m.Rebuild(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if r.Computed != r.Answers || r.Reused != 0 {
			t.Fatalf("a rebuild reused stored answers: %+v", r)
		}
	}
	if len(inc.m) != len(reb.m) {
		t.Fatalf("incremental stored %d, rebuild %d", len(inc.m), len(reb.m))
	}
	for k, e := range inc.m {
		if got := reb.m[k]; !bytes.Equal(got.body, e.body) || got.deps != e.deps {
			t.Fatalf("%v differs between rebuild and incremental", k)
		}
	}
}

// When the day turns, the buckets move with it: the new dates are stored, and
// yesterday's +0 is no longer a bucket.
func TestTheBucketsMoveWithTheDay(t *testing.T) {
	v := viewOf(t, fixtures(t))
	day := fixtureToday
	m := New(v, NewMemory(), Options{Today: func() time.Time { return day }, Engine: "test"})
	node := v.MaterialisableNodes()[0]
	before := m.Buckets(node)
	day = day.AddDate(0, 0, 1)
	after := m.Buckets(node)
	if !slices.ContainsFunc(after, fixtureToday.AddDate(0, 0, 1).Equal) || slices.ContainsFunc(after, fixtureToday.Equal) && !slices.ContainsFunc(v.DecisionDates(node), fixtureToday.Equal) {
		t.Fatalf("buckets did not move: %v -> %v", before, after)
	}
	r, err := m.Warm(context.Background())
	if err != nil || r.Computed == 0 {
		t.Fatalf("the new day's buckets were not computed: %+v %v", r, err)
	}
}

// Another engine's answers are not reused: a build that changed the engine
// recomputes rather than serving what older code stored.
func TestAnotherEnginesAnswersAreMisses(t *testing.T) {
	ctx := context.Background()
	v := viewOf(t, fixtures(t))
	store := NewMemory()
	if _, err := newMat(v, store).Warm(ctx); err != nil {
		t.Fatal(err)
	}
	other := New(v, store, Options{Today: func() time.Time { return fixtureToday }, Engine: "other"})
	r, err := other.Warm(ctx)
	if err != nil || r.Reused != 0 {
		t.Fatalf("another engine reused %d answers (%v)", r.Reused, err)
	}
}

func TestTheCacheFileIsOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.db")
	s, err := OpenSQLite(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %o, want 600", fi.Mode().Perm())
	}
}

// failing is a store that cannot be read or written.
type failing struct{}

func (failing) Get(context.Context, Key) ([]byte, bool, error) { return nil, false, os.ErrPermission }
func (failing) Put(context.Context, Key, int64, []byte) error  { return os.ErrPermission }
func (failing) Clear(context.Context) error                    { return os.ErrPermission }
func (failing) Close() error                                   { return nil }

// A store that fails slows serving and is logged; it never changes an answer.
func TestAFailingStoreFallsBackToLive(t *testing.T) {
	v := viewOf(t, fixtures(t))
	logged := 0
	m := New(v, failing{}, Options{Today: func() time.Time { return fixtureToday }, Engine: "test",
		Log: func(string, ...any) { logged++ }})
	for _, p := range v.Personas() {
		for _, node := range v.MaterialisableNodes() {
			got, ok := m.Heat(p.PartyUUID, node, fixtureToday, view.AxisNIST)
			want, wok := v.Heat(p.PartyUUID, node, fixtureToday, view.AxisNIST)
			if ok != wok || encode(t, got) != encode(t, want) {
				t.Fatalf("%s: a failing store changed the answer", node)
			}
			gn, _ := m.NextAction(p.PartyUUID, node, fixtureToday)
			wn, _ := v.NextAction(p.PartyUUID, node, fixtureToday)
			if encode(t, gn) != encode(t, wn) {
				t.Fatalf("%s: a failing store changed the next action", node)
			}
		}
	}
	if logged == 0 {
		t.Error("the store's failures were not logged")
	}
	if _, err := m.Warm(context.Background()); err == nil {
		t.Error("Warm hid the store's failure")
	}
	if _, err := m.Rebuild(context.Background()); err == nil {
		t.Error("Rebuild hid the store's failure")
	}
}

// What is not stored is the view's, unchanged.
func TestTheRestIsTheViewsAnswer(t *testing.T) {
	v := viewOf(t, fixtures(t))
	m := newMat(v, NewMemory())
	for _, p := range everyone(v) {
		if encode(t, m.Subtree(p)) != encode(t, v.Subtree(p)) {
			t.Fatal("tree differs")
		}
		for _, node := range v.MaterialisableNodes() {
			gc, gok := m.Cell(p, node, "AC", fixtureToday, view.AxisNIST)
			wc, wok := v.Cell(p, node, "AC", fixtureToday, view.AxisNIST)
			if gok != wok || encode(t, gc) != encode(t, wc) {
				t.Fatal("cell differs")
			}
		}
		for _, c := range v.Chains() {
			g, gok := m.Chain(p, c.Requirement)
			w, wok := v.Chain(p, c.Requirement)
			if gok != wok || encode(t, g) != encode(t, w) {
				t.Fatal("chain differs")
			}
		}
		for _, ref := range []string{"bgm-grants", "ods-portal", "nope"} {
			ge, gok := m.Export(p, ref)
			we, wok := v.Export(p, ref)
			if gok != wok || encode(t, ge) != encode(t, we) {
				t.Fatal("export differs")
			}
			for _, d := range we.Documents {
				gb, _ := m.Document(p, d.Href)
				wb, _ := v.Document(p, d.Href)
				if !bytes.Equal(gb, wb) {
					t.Fatal("document differs")
				}
			}
		}
	}
}

func TestTheSQLiteCacheClearsAndReopens(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "cache.db")
	v := viewOf(t, fixtures(t))
	s, err := OpenSQLite(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newMat(v, s).Warm(ctx); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	s, err = OpenSQLite(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	m := newMat(v, s)
	if r, _ := m.Warm(ctx); r.Computed != 0 {
		t.Fatalf("a reopened cache recomputed %d answers", r.Computed)
	}
	if r, _ := m.Rebuild(ctx); r.Reused != 0 || r.Computed != r.Answers {
		t.Fatalf("rebuild over sqlite reused answers: %+v", r)
	}
	if _, err := OpenSQLite(ctx, ""); err == nil {
		t.Error("an empty path was accepted")
	}
}

// The KSI crosswalk is an input to every node's answers (#19, P2-5): a
// changed crosswalk is a miss for every node on both axes, and the KSI heat
// served afterwards is the new one. Nothing about it is cached by node.
func TestAChangedCrosswalkInvalidatesEveryNode(t *testing.T) {
	const crosswalk = "oscal/mapping-fedramp-20x-ksi.json"
	base := fixtures(t)
	v := viewOf(t, base)
	m := newMat(v, NewMemory())
	first, err := m.Warm(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if want := len(v.MaterialisableNodes()); first.Nodes != want || first.Answers == 0 {
		t.Fatalf("premise: warmed %+v", first)
	}

	// Drop the Identity and Access Management theme's indicators.
	var doc map[string]any
	if err := json.Unmarshal(base[crosswalk].Data, &doc); err != nil {
		t.Fatal(err)
	}
	set := doc["mapping-collection"].(map[string]any)["mappings"].([]any)[0].(map[string]any)
	var kept []any
	for _, mp := range set["maps"].([]any) {
		src := mp.(map[string]any)["sources"].([]any)[0].(map[string]any)["id-ref"].(string)
		if !bytes.HasPrefix([]byte(src), []byte("ksi-iam-")) {
			kept = append(kept, mp)
		}
	}
	if len(kept) == len(set["maps"].([]any)) {
		t.Fatal("premise: the crosswalk has no IAM indicators to drop")
	}
	set["maps"] = kept
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	edited := fstest.MapFS{}
	for p, f := range base {
		edited[p] = f
	}
	edited[crosswalk] = &fstest.MapFile{Data: b}
	nv := viewOf(t, edited)
	m.SetView(nv, 1)

	again, err := m.Warm(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if again.Reused != 0 || again.Computed != again.Answers || len(again.Recomputed) != again.Nodes {
		t.Errorf("a changed crosswalk reused stored answers: %+v", again)
	}
	changed := 0
	for _, node := range nv.MaterialisableNodes() {
		for _, party := range everyone(nv) {
			got, ok := m.Heat(party, node, fixtureToday, view.AxisKSI)
			want, _ := nv.Heat(party, node, fixtureToday, view.AxisKSI)
			if ok && encode(t, got) != encode(t, want) {
				t.Fatalf("%s: served the old crosswalk's heat", node)
			}
			if old, _ := v.Heat(party, node, fixtureToday, view.AxisKSI); ok && encode(t, old) != encode(t, got) {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("premise: dropping a theme changed no KSI heat")
	}
}
