package grants

import (
	"errors"
	"os"
	"strings"
	"testing"
)

const fixture = "../../fixtures/oscal/ssp-bgm-grants.json"

func fixtureSSP(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// inParties edits only after metadata.responsible-parties. Earlier matches are
// control implementations' responsible-roles, which grant nothing.
func inParties(t *testing.T, ssp, old, repl string) string {
	t.Helper()
	i := strings.Index(ssp, `"responsible-parties"`)
	if i < 0 {
		t.Fatal("the fixture has no responsible-parties")
	}
	out := ssp[:i] + strings.Replace(ssp[i:], old, repl, 1)
	if out == ssp {
		t.Fatalf("replacing %q changed nothing, so the test would prove nothing", old)
	}
	return out
}

func mustRead(t *testing.T, ssp string) Set {
	t.Helper()
	s, err := Read([]byte(ssp))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The fixture's three contract roles, one party each: the grants the tree
// binds from the same document (internal/tree TestRolesBindToTheRightTier).
func TestReadReturnsEveryGrantTheFixtureDeclares(t *testing.T) {
	s := mustRead(t, fixtureSSP(t))
	want := []Grant{
		{Role: "authorizing-official", Party: "d525eea8-a8b6-595e-9bd9-84ae9ba7ba01"},
		{Role: "system-owner", Party: "ca3593e0-7813-5676-a0ee-012cc44e8fb8"},
	}
	for _, g := range want {
		if !s.grants[g] {
			t.Errorf("missing %+v", g)
		}
	}
	if s.Len() != 3 {
		t.Errorf("%d grants, want 3", s.Len())
	}
	if s.names["ca3593e0-7813-5676-a0ee-012cc44e8fb8"] == "" {
		t.Error("the system owner's party name was not read")
	}
}

func TestAnSSPWithNoResponsiblePartiesHasNoGrants(t *testing.T) {
	s := mustRead(t, `{"system-security-plan":{"uuid":"u","metadata":{"title":"t"}}}`)
	if s.Len() != 0 {
		t.Errorf("%d grants", s.Len())
	}
}

// An entry that cannot be read is refused, never skipped: skipping it would
// hide the grant from the comparison.
func TestReadRefusesWhatItCannotCompare(t *testing.T) {
	for name, body := range map[string]string{
		"not JSON":       `{`,
		"not an SSP":     `{"assessment-results":{"uuid":"u"}}`,
		"no role-id":     `{"system-security-plan":{"metadata":{"responsible-parties":[{"party-uuids":["p"]}]}}}`,
		"no party":       `{"system-security-plan":{"metadata":{"responsible-parties":[{"role-id":"system-owner","party-uuids":[]}]}}}`,
		"an empty party": `{"system-security-plan":{"metadata":{"responsible-parties":[{"role-id":"system-owner","party-uuids":[""]}]}}}`,
	} {
		if _, err := Read([]byte(body)); err == nil {
			t.Errorf("%s: read without error", name)
		}
	}
	if _, err := Read([]byte(`{"catalog":{}}`)); !errors.Is(err, ErrNotSSP) {
		t.Errorf("a non-SSP: %v, want ErrNotSSP", err)
	}
}

func TestARoleMovedToAnotherPartyIsOneRemovedAndOneAdded(t *testing.T) {
	ssp := fixtureSSP(t)
	moved := inParties(t, ssp, "ca3593e0-7813-5676-a0ee-012cc44e8fb8", "11111111-1111-5111-8111-111111111111")
	got := Diff(mustRead(t, ssp), mustRead(t, moved))
	if len(got) != 2 {
		t.Fatalf("%d changes, want 2: %+v", len(got), got)
	}
	if got[0].Op != Removed || got[0].Party != "ca3593e0-7813-5676-a0ee-012cc44e8fb8" || got[0].Role != "system-owner" || got[0].Name == "" {
		t.Errorf("first change %+v, want the old system owner removed, named", got[0])
	}
	if got[1].Op != Added || got[1].Party != "11111111-1111-5111-8111-111111111111" || got[1].Role != "system-owner" {
		t.Errorf("second change %+v, want the new party added", got[1])
	}
}

func TestARoleAddedToAPartyIsReported(t *testing.T) {
	ssp := fixtureSSP(t)
	widened := inParties(t, ssp, `"role-id": "system-owner"`, `"role-id": "authorizing-official"`)
	got := Diff(mustRead(t, ssp), mustRead(t, widened))
	var added, removed int
	for _, c := range got {
		switch c.Op {
		case Added:
			added++
			if c.Role != "authorizing-official" {
				t.Errorf("added %+v", c)
			}
		case Removed:
			removed++
		}
	}
	if added != 1 || removed != 1 {
		t.Errorf("%d added, %d removed, want 1 and 1: %+v", added, removed, got)
	}
}

// A content edit, including renaming a party, grants nothing.
func TestAContentEditIsNotAGrantChange(t *testing.T) {
	ssp := fixtureSSP(t)
	edited := strings.Replace(ssp, `"title": "`, `"title": "Edited `, 1)
	if edited == ssp {
		t.Fatal("the edit changed nothing")
	}
	if got := Diff(mustRead(t, ssp), mustRead(t, edited)); len(got) != 0 {
		t.Errorf("a content edit reported %+v", got)
	}
}

func TestEverythingIsAddedAgainstNothingAndRemovedToNothing(t *testing.T) {
	s := mustRead(t, fixtureSSP(t))
	for _, tc := range []struct {
		op            Op
		before, after Set
	}{{Added, Set{}, s}, {Removed, s, Set{}}} {
		got := Diff(tc.before, tc.after)
		if len(got) != s.Len() {
			t.Fatalf("%s: %d changes, want %d", tc.op, len(got), s.Len())
		}
		for _, c := range got {
			if c.Op != tc.op {
				t.Errorf("%s: got %+v", tc.op, c)
			}
		}
	}
}

// #156: a party keeps its role while its external-ids change. The grant is the
// same on paper; a different person now holds it.
func withExternalID(t *testing.T, ssp, party, id string) string {
	t.Helper()
	i := strings.Index(ssp, `"parties"`)
	j := strings.Index(ssp[i:], `"uuid": "`+party+`"`)
	if i < 0 || j < 0 {
		t.Fatalf("party %s is not declared", party)
	}
	at := i + j
	return ssp[:at] + `"external-ids": [{"scheme": "https://idp.fixtures.example", "id": "` + id + `"}], ` + ssp[at:]
}

func TestAPartyWhoseExternalIDsChangeIsRepointed(t *testing.T) {
	const so = "ca3593e0-7813-5676-a0ee-012cc44e8fb8"
	ssp := withExternalID(t, fixtureSSP(t), so, "alice")
	moved := withExternalID(t, fixtureSSP(t), so, "mallory")
	got := Diff(mustRead(t, ssp), mustRead(t, moved))
	if len(got) != 1 || got[0].Op != Repointed || got[0].Party != so || got[0].Role != "system-owner" || got[0].Name == "" {
		t.Fatalf("changes %+v, want the system owner repointed", got)
	}
	// Gaining external-ids for the first time is a repoint too: before, no
	// signed-in user held the role.
	if got := Diff(mustRead(t, fixtureSSP(t)), mustRead(t, ssp)); len(got) != 1 || got[0].Op != Repointed {
		t.Errorf("first external-ids: %+v", got)
	}
	// The same external-ids are no change.
	if got := Diff(mustRead(t, ssp), mustRead(t, ssp)); len(got) != 0 {
		t.Errorf("unchanged: %+v", got)
	}
}

// A party that holds no role can change who it is without granting anything.
func TestAnUnboundPartysExternalIDsAreNotAGrantChange(t *testing.T) {
	ssp := fixtureSSP(t)
	s := mustRead(t, ssp)
	var unbound string
	for party := range s.names {
		bound := false
		for g := range s.grants {
			bound = bound || g.Party == party
		}
		if !bound {
			unbound = party
			break
		}
	}
	if unbound == "" {
		t.Fatal("every fixture party holds a role; the test needs one that does not")
	}
	if got := Diff(s, mustRead(t, withExternalID(t, ssp, unbound, "x"))); len(got) != 0 {
		t.Errorf("an unbound party's external-ids reported %+v", got)
	}
}

// The same external-ids in another order name the same users: no repoint.
func TestReorderedExternalIDsAreNotARepoint(t *testing.T) {
	const so = "ca3593e0-7813-5676-a0ee-012cc44e8fb8"
	two := func(a, b string) string {
		ssp := fixtureSSP(t)
		i := strings.Index(ssp, `"parties"`)
		j := strings.Index(ssp[i:], `"uuid": "`+so+`"`)
		return ssp[:i+j] + `"external-ids": [{"scheme": "https://idp.fixtures.example", "id": "` + a + `"}, {"scheme": "https://idp.fixtures.example", "id": "` + b + `"}], ` + ssp[i+j:]
	}
	if got := Diff(mustRead(t, two("alice", "alice-admin")), mustRead(t, two("alice-admin", "alice"))); len(got) != 0 {
		t.Errorf("a reorder reported %+v", got)
	}
}
