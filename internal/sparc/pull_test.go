package sparc

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeFetcher stands in for the client, whose transport is tested in
// internal/ These tests are about the folder.
type fakeFetcher struct {
	docs    map[Kind][]Document
	fail    map[string]error // key → export error
	listErr map[Kind]error
	bodies  map[string]string // key → export body, in place of a minimal one
}

func (f *fakeFetcher) List(_ context.Context, k Kind) ([]Document, error) {
	return f.docs[k], f.listErr[k]
}

func (f *fakeFetcher) Export(_ context.Context, d Document) (Result, error) {
	if err := f.fail[d.Key()]; err != nil {
		return Result{}, err
	}
	if b, ok := f.bodies[d.Key()]; ok {
		return Result{Body: []byte(b)}, nil
	}
	return Result{Body: []byte(oscalBody(d.Kind, d.Key()))}, nil
}

func fetcherWith(keys map[Kind][]string) *fakeFetcher {
	f := &fakeFetcher{docs: map[Kind][]Document{}, fail: map[string]error{}, listErr: map[Kind]error{}, bodies: map[string]string{}}
	for k, ks := range keys {
		for _, key := range ks {
			f.docs[k] = append(f.docs[k], Document{Kind: k, Slug: key})
		}
	}
	return f
}

func ls(t *testing.T, dir string) string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name())
	}
	return strings.Join(names, " ")
}

func TestPullWritesEachKindUnderTheMockNames(t *testing.T) {
	out := filepath.Join(t.TempDir(), "oscal")
	f := fetcherWith(map[Kind][]string{SSP: {"alpha"}, SAR: {"alpha-sar"}, POAM: {"7"}, Mapping: {"ksi"}})
	var log bytes.Buffer
	if code := Pull(context.Background(), f, out, &log); code != 0 {
		t.Fatalf("exit %d: %s", code, log.String())
	}
	if got := ls(t, out); got != ".sparcpull mapping-ksi.json poam-7.json sar-alpha-sar.json ssp-alpha.json" {
		t.Fatalf("wrote %q", got)
	}
	st, _ := os.Stat(out)
	if st.Mode().Perm()&0o077 != 0 {
		t.Errorf("out is %v, want owner-only", st.Mode().Perm())
	}
	st, _ = os.Stat(filepath.Join(out, "ssp-alpha.json"))
	if st.Mode().Perm()&0o077 != 0 {
		t.Errorf("a document is %v, want owner-only", st.Mode().Perm())
	}
}

func TestAnUnmarkedFolderWithFilesIsRefused(t *testing.T) {
	out := t.TempDir()
	if err := os.WriteFile(filepath.Join(out, "ssp-mine.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if code := Pull(context.Background(), fetcherWith(nil), out, &log); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if _, err := os.Stat(filepath.Join(out, "ssp-mine.json")); err != nil {
		t.Fatalf("the tester's file was touched: %v", err)
	}
}

func TestACleanRunRemovesWhatSPARCNoLongerLists(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	var log bytes.Buffer
	Pull(context.Background(), fetcherWith(map[Kind][]string{SSP: {"a", "b"}}), out, &log)
	if err := os.WriteFile(filepath.Join(out, "notes.txt"), []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := Pull(context.Background(), fetcherWith(map[Kind][]string{SSP: {"a"}}), out, &log); code != 0 {
		t.Fatalf("exit %d: %s", code, log.String())
	}
	if got := ls(t, out); got != ".sparcpull notes.txt ssp-a.json" {
		t.Fatalf("after pruning: %q", got)
	}
	if !strings.Contains(log.String(), "removed ssp-b.json") {
		t.Errorf("the removal was not reported: %s", log.String())
	}
}

// A mapping SPARC stops listing goes the way a document does: pruning keys
// off Kinds, so the mapping- prefix is sparcpull's own.
func TestACleanRunRemovesAMappingSPARCNoLongerLists(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	var log bytes.Buffer
	Pull(context.Background(), fetcherWith(map[Kind][]string{Mapping: {"ksi", "rev4-rev5"}}), out, &log)
	if code := Pull(context.Background(), fetcherWith(map[Kind][]string{Mapping: {"ksi"}}), out, &log); code != 0 {
		t.Fatalf("exit %d: %s", code, log.String())
	}
	if got := ls(t, out); got != ".sparcpull mapping-ksi.json" {
		t.Fatalf("after pruning: %q", got)
	}
}

func TestAFailedRunRemovesNothingAndExitsOne(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	var log bytes.Buffer
	Pull(context.Background(), fetcherWith(map[Kind][]string{SSP: {"a", "b"}}), out, &log)

	f := fetcherWith(map[Kind][]string{SSP: {"a"}, SAR: {"bad"}})
	f.fail["bad"] = ErrNotConformed
	f.listErr[POAM] = errors.New("poam list down")
	log.Reset()
	if code := Pull(context.Background(), f, out, &log); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if got := ls(t, out); got != ".sparcpull ssp-a.json ssp-b.json" {
		t.Fatalf("a failed run changed the folder to %q", got)
	}
	for _, want := range []string{"does not conform", "poam list down", "2 failure(s)"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log lacks %q: %s", want, log.String())
		}
	}
}

// #155: a pull reports the grants it adds or removes, apart from the counts,
// so a privilege change is not hidden inside "1 transferred".

const grantFixture = "../../fixtures/oscal/ssp-bgm-grants.json"

func grantSSP(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(grantFixture)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// moveSystemOwner hands the fixture's system-owner role to another party.
func moveSystemOwner(t *testing.T, ssp string) string {
	t.Helper()
	i := strings.Index(ssp, `"responsible-parties"`)
	out := ssp[:i] + strings.Replace(ssp[i:], "ca3593e0-7813-5676-a0ee-012cc44e8fb8", "11111111-1111-5111-8111-111111111111", 1)
	if out == ssp {
		t.Fatal("the edit changed nothing")
	}
	return out
}

func pullBodies(t *testing.T, out string, bodies map[string]string) (int, string) {
	t.Helper()
	keys := map[Kind][]string{}
	for k := range bodies {
		keys[SSP] = append(keys[SSP], k)
	}
	f := fetcherWith(keys)
	f.bodies = bodies
	var log bytes.Buffer
	code := Pull(context.Background(), f, out, &log)
	return code, log.String()
}

func grantLines(log string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.HasPrefix(l, "grant ") {
			out = append(out, l)
		}
	}
	return out
}

func TestAFirstPullReportsEveryGrantAsAdded(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	code, log := pullBodies(t, out, map[string]string{"bgm": grantSSP(t)})
	if code != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	lines := grantLines(log)
	if len(lines) != 6 || !strings.Contains(log, "6 grant change(s)") {
		t.Fatalf("grant lines %q\n%s", lines, log)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "grant added   ssp-bgm.json ") {
			t.Errorf("line %q", l)
		}
	}
}

func TestARoleHandedToAnotherPartyIsReportedBothWays(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	ssp := grantSSP(t)
	pullBodies(t, out, map[string]string{"bgm": ssp})
	code, log := pullBodies(t, out, map[string]string{"bgm": moveSystemOwner(t, ssp)})
	if code != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	lines := grantLines(log)
	if len(lines) != 2 {
		t.Fatalf("grant lines %q", lines)
	}
	if !strings.HasPrefix(lines[0], "grant removed ssp-bgm.json system-owner ca3593e0-7813-5676-a0ee-012cc44e8fb8 \"") {
		t.Errorf("removal %q, want the old owner, named", lines[0])
	}
	if lines[1] != "grant added   ssp-bgm.json system-owner 11111111-1111-5111-8111-111111111111" {
		t.Errorf("addition %q", lines[1])
	}
}

func TestAContentEditReportsNoGrantChange(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	ssp := grantSSP(t)
	pullBodies(t, out, map[string]string{"bgm": ssp})
	edited := strings.Replace(ssp, `"title": "`, `"title": "Edited `, 1)
	code, log := pullBodies(t, out, map[string]string{"bgm": edited})
	if code != 0 || len(grantLines(log)) != 0 || !strings.Contains(log, "0 grant change(s)") {
		t.Errorf("exit %d\n%s", code, log)
	}
}

func TestAPrunedSSPReportsItsGrantsRemoved(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	ssp := grantSSP(t)
	pullBodies(t, out, map[string]string{"bgm": ssp, "other": oscalBody(SSP, "o")})
	code, log := pullBodies(t, out, map[string]string{"other": oscalBody(SSP, "o")})
	if code != 0 {
		t.Fatalf("exit %d: %s", code, log)
	}
	lines := grantLines(log)
	if len(lines) != 6 {
		t.Fatalf("grant lines %q", lines)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "grant removed ssp-bgm.json ") {
			t.Errorf("line %q", l)
		}
	}
	if !strings.Contains(log, "removed ssp-bgm.json") {
		t.Errorf("the file removal was not reported: %s", log)
	}
}

// A previous copy whose grants cannot be read stops the run for that SSP and
// keeps it: replacing it would let a grant change pass unreported.
func TestAnUnreadablePreviousCopyIsAFailureAndIsKept(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	pullBodies(t, out, map[string]string{"bgm": grantSSP(t)})
	bad := []byte(`{"system-security-plan":{"metadata":{"responsible-parties":[{"party-uuids":["p"]}]}}}`)
	if err := os.WriteFile(filepath.Join(out, "ssp-bgm.json"), bad, 0o600); err != nil {
		t.Fatal(err)
	}
	code, log := pullBodies(t, out, map[string]string{"bgm": grantSSP(t)})
	if code != 1 || !strings.Contains(log, "previous copy's grants cannot be read") {
		t.Fatalf("exit %d\n%s", code, log)
	}
	if got, _ := fs.ReadFile(os.DirFS(out), "ssp-bgm.json"); string(got) != string(bad) {
		t.Error("the unreadable copy was replaced")
	}
}

func TestAnExportWhoseGrantsCannotBeReadIsNotWritten(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	code, log := pullBodies(t, out, map[string]string{"bgm": `{"system-security-plan":{"metadata":{"responsible-parties":[{"role-id":"system-owner","party-uuids":[""]}]}}}`})
	if code != 1 || !strings.Contains(log, "export's grants cannot be read") {
		t.Fatalf("exit %d\n%s", code, log)
	}
	if _, err := os.Stat(filepath.Join(out, "ssp-bgm.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the export was written: %v", err)
	}
}

// A pruned SSP that cannot be read stops the prune, so its grants cannot
// disappear unreported.
func TestAnUnreadableSSPAboutToBePrunedStopsThePrune(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	pullBodies(t, out, map[string]string{"bgm": grantSSP(t), "other": oscalBody(SSP, "o")})
	if err := os.WriteFile(filepath.Join(out, "ssp-bgm.json"), []byte(`{`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, log := pullBodies(t, out, map[string]string{"other": oscalBody(SSP, "o")})
	if code != 1 || !strings.Contains(log, "nothing was removed") {
		t.Fatalf("exit %d\n%s", code, log)
	}
	if _, err := os.Stat(filepath.Join(out, "ssp-bgm.json")); err != nil {
		t.Errorf("the unreadable SSP was pruned: %v", err)
	}
}

// #156: the system owner keeps the role while the user it names changes.
func TestARepointedPartyIsReported(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o")
	ssp := grantSSP(t)
	idFor := func(id string) string {
		i := strings.Index(ssp, `"parties"`)
		j := strings.Index(ssp[i:], `"uuid": "ca3593e0-7813-5676-a0ee-012cc44e8fb8"`)
		return ssp[:i+j] + `"external-ids": [{"scheme": "https://idp.example", "id": "` + id + `"}], ` + ssp[i+j:]
	}
	pullBodies(t, out, map[string]string{"bgm": idFor("alice")})
	code, log := pullBodies(t, out, map[string]string{"bgm": idFor("mallory")})
	lines := grantLines(log)
	if code != 0 || len(lines) != 4 || !strings.HasPrefix(lines[0], "grant repointed ssp-bgm.json system-owner ca3593e0-7813-5676-a0ee-012cc44e8fb8 \"") {
		t.Errorf("exit %d, lines %q", code, lines)
	}
	if !strings.HasSuffix(lines[1], " at component 1e0d3586-ddd0-59bd-97f9-19eaad9c6aea") {
		t.Errorf("a component grant's line does not name its component: %q", lines[1])
	}
}
