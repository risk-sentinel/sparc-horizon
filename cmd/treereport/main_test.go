package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

func runIt(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func decode(t *testing.T, out string) report {
	t.Helper()
	var r report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("-json output does not decode: %v\n%s", err, out)
	}
	return r
}

// planted copies the fixtures and edits one SSP, so a test can show a defect
// is reported without the rest of the report going missing.
func planted(t *testing.T, edit func(ssp string) string, extra map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "oscal")
	if err := os.CopyFS(dir, os.DirFS("../../fixtures/oscal")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile("ssp-bgm-grants.json")
	if err != nil {
		t.Fatal(err)
	}
	edited := edit(string(b))
	if edited == string(b) {
		t.Fatal("the edit changed nothing, so the test would prove nothing")
	}
	if err := root.WriteFile("ssp-bgm-grants.json", []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, body := range extra {
		if err := root.WriteFile(name, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// inParties replaces the first old after the SSP's metadata responsible-parties,
// the assembly the tree reads roles from. Earlier occurrences are control
// implementations' responsible-roles, which it does not.
func inParties(ssp, old, repl string) string {
	i := strings.Index(ssp, `"responsible-parties"`)
	if i < 0 {
		return ssp
	}
	return ssp[:i] + strings.Replace(ssp[i:], old, repl, 1)
}

func TestTheFixturesReportNothingAndExitZero(t *testing.T) {
	code, out, errOut := runIt(t, "../../fixtures")
	if code != 0 {
		t.Fatalf("exit %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "7 SSP") || !strings.Contains(out, "nothing failed to read or join") {
		t.Errorf("report %q", out)
	}
}

// NIST's example links by path to XML siblings that are not loaded, so its
// placements are fallbacks: the same problems internal/view's
// TestNISTPlacementsAreReported asserts, now reachable without the server.
func TestNISTsExamplesReportTheirPlacementsAndExitOne(t *testing.T) {
	code, out, _ := runIt(t, "-json", "-role-alias", "owner=system-owner", "../../internal/oscal/testdata/nist")
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	r := decode(t, out)
	var placed, implicit bool
	for _, p := range r.Problems {
		placed = placed || (p.Stage == view.StageLink && strings.Contains(p.Detail, "placed in ifa_ssp-example.json"))
	}
	for _, f := range r.Findings {
		implicit = implicit || f.Kind == tree.FindingImplicitFederation
		if f.Path != "ifa_ssp-example.json" {
			t.Errorf("a tree finding names %q, want the SSP's file", f.Path)
		}
	}
	if !placed || !implicit {
		t.Errorf("placement reported %v, implicit federation reported %v: %+v", placed, implicit, r)
	}
	// Implicit federation is informational: it is listed, not counted.
	if r.Failing != len(r.Findings)+len(r.Problems)-1 {
		t.Errorf("failing %d of %d findings and %d problems", r.Failing, len(r.Findings), len(r.Problems))
	}
}

// Every planted defect is reported with its kind, and the rest of the set
// still reads: the property internal/tree's findings tests assert for the
// builder, carried through to the report.
func TestPlantedDefectsAreReportedWithTheirKind(t *testing.T) {
	dir := planted(t, func(ssp string) string {
		ssp = inParties(ssp, "ca3593e0-7813-5676-a0ee-012cc44e8fb8", "11111111-1111-5111-8111-111111111111")
		return inParties(ssp, `"role-id": "information-system-security-officer"`, `"role-id": "chief-wizard"`)
	}, map[string]string{"broken.json": `{"system-security-plan": {"uuid": 7}}`})

	code, out, errOut := runIt(t, "-json", dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\n%s", code, errOut)
	}
	r := decode(t, out)
	kinds := map[string]bool{}
	for _, f := range r.Findings {
		kinds[f.Kind] = true
	}
	for _, want := range []string{tree.FindingUnknownParty, tree.FindingUnknownRole} {
		if !kinds[want] {
			t.Errorf("no %s finding: %+v", want, r.Findings)
		}
	}
	if r.Counts[view.StageLoad] != 1 || r.Problems[0].Path != "broken.json" {
		t.Errorf("the undecodable file is not the one load problem: %+v", r.Problems)
	}
	if !strings.Contains(r.Summary, "7 SSP") {
		t.Errorf("the other SSPs went missing: %q", r.Summary)
	}
}

func TestTheTableNamesKindAndFile(t *testing.T) {
	dir := planted(t, func(ssp string) string {
		return inParties(ssp, `"role-id": "information-system-security-officer"`, `"role-id": "chief-wizard"`)
	}, nil)
	code, out, _ := runIt(t, dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	for _, want := range []string{"STAGE", "unknown-role", "ssp-bgm-grants.json", "1 tree finding(s), 0 other problem(s); 1 count against the folder"} {
		if !strings.Contains(out, want) {
			t.Errorf("table lacks %q:\n%s", want, out)
		}
	}
}

func TestUsageAndUnreadableFoldersExitTwo(t *testing.T) {
	empty := t.TempDir()
	for name, args := range map[string][]string{
		"no folder":       {},
		"two folders":     {"a", "b"},
		"missing folder":  {filepath.Join(empty, "absent")},
		"empty folder":    {empty},
		"bad role alias":  {"-role-alias", "owner=janitor", "../../fixtures"},
		"malformed alias": {"-role-alias", "owner", "../../fixtures"},
	} {
		if code, out, errOut := runIt(t, args...); code != 2 {
			t.Errorf("%s: exit %d, want 2\n%s%s", name, code, out, errOut)
		}
	}
	if code, _, _ := runIt(t, "-h"); code != 0 {
		t.Errorf("-h exits %d, want 0", code)
	}
}

// A folder with files but no SSP has no tree, so it is unreadable as a set;
// what did load is still printed with the error.
func TestAFolderWithoutAnSSPShowsItsLoadProblems(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte(`{"system-security-plan": {"uuid": 7}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runIt(t, dir)
	if code != 2 || !strings.Contains(errOut, "broken.json: load:") {
		t.Errorf("exit %d, stderr %q", code, errOut)
	}
}

// The folder is sparcpull's; the report must leave it as it found it.
func TestTheReportWritesNothingIntoTheFolder(t *testing.T) {
	dir := planted(t, func(ssp string) string {
		return inParties(ssp, `"role-id": "information-system-security-officer"`, `"role-id": "chief-wizard"`)
	}, nil)
	before, _ := os.ReadDir(dir)
	runIt(t, "-json", dir)
	after, _ := os.ReadDir(dir)
	if len(before) != len(after) {
		t.Errorf("%d entries before, %d after", len(before), len(after))
	}
}

// #156: with a trusted issuer, a role holder no subject identifies is
// reported. The fixtures carry no external-ids, as SPARC's exports do not
// until sparc#1422, so every role holder is.
func TestAnIssuerReportsRoleHoldersNoSubjectIdentifies(t *testing.T) {
	code, out, _ := runIt(t, "-json", "-issuer", "https://idp.fixtures.example", "../../fixtures")
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	r := decode(t, out)
	n := 0
	for _, f := range r.Findings {
		if f.Kind == tree.FindingUnmappedParty {
			n++
			if !strings.HasPrefix(filepath.Base(f.Path), "ssp-") {
				t.Errorf("finding names %q, want the SSP's file", f.Path)
			}
		}
	}
	if n == 0 || r.Failing != n {
		t.Errorf("%d unmapped-party findings, %d failing: %+v", n, r.Failing, r.Findings)
	}
	// Without -issuer the same folder is clean: identity is not evaluated.
	if code, _, _ := runIt(t, "../../fixtures"); code != 0 {
		t.Errorf("without -issuer: exit %d", code)
	}
}

func TestAnIssuerMustBeAnHTTPSURL(t *testing.T) {
	for _, bad := range []string{"http://idp.example", "idp.example", "https://", ""} {
		if code, _, _ := runIt(t, "-issuer", bad, "../../fixtures"); code != 2 {
			t.Errorf("-issuer %q: exit %d, want 2", bad, code)
		}
	}
}
