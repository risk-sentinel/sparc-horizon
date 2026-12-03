package grants

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"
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
	// Three from responsible-parties, and the system owner again at each of
	// the three components whose responsible-roles name them (#166).
	if s.Len() != 6 {
		t.Errorf("%d grants, want 6", s.Len())
	}
	n := 0
	for g := range s.grants {
		if g.Component != "" {
			n++
			if g.Role != "system-owner" || g.Party != "ca3593e0-7813-5676-a0ee-012cc44e8fb8" {
				t.Errorf("component grant %+v", g)
			}
		}
	}
	if n != 3 {
		t.Errorf("%d component grants, want 3", n)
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
	// The system owner's four grants: the boundary's, and one per component.
	if len(got) != 4 {
		t.Fatalf("changes %+v, want the system owner's 4 grants repointed", got)
	}
	for _, c := range got {
		if c.Op != Repointed || c.Party != so || c.Role != "system-owner" || c.Name == "" {
			t.Errorf("change %+v", c)
		}
	}
	// Gaining external-ids for the first time is a repoint too: before, no
	// signed-in user held the role.
	if got := Diff(mustRead(t, fixtureSSP(t)), mustRead(t, ssp)); len(got) != 4 || got[0].Op != Repointed {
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

// #166: grants a component's responsible-roles declares.

const (
	compApp = "1e0d3586-ddd0-59bd-97f9-19eaad9c6aea"
	soParty = "ca3593e0-7813-5676-a0ee-012cc44e8fb8"
	isso    = "2ee39e09-fc22-50f9-ad38-ff397563e967"
)

// editSSP decodes the fixture, applies edit, and encodes it again.
func editSSP(t *testing.T, edit func(*oscal.SystemSecurityPlan)) string {
	t.Helper()
	var doc oscal.OscalCompleteSchema
	if err := json.Unmarshal([]byte(fixtureSSP(t)), &doc); err != nil {
		t.Fatal(err)
	}
	edit(doc.SystemSecurityPlan)
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func component(t *testing.T, ssp *oscal.SystemSecurityPlan, id string) *oscal.SystemComponent {
	t.Helper()
	for i := range ssp.SystemImplementation.Components {
		if c := &ssp.SystemImplementation.Components[i]; c.UUID == id {
			return c
		}
	}
	t.Fatalf("component %s is not in the fixture", id)
	return nil
}

func TestAComponentsOwnerChangedIsReportedAtThatComponent(t *testing.T) {
	before := mustRead(t, fixtureSSP(t))
	after := mustRead(t, editSSP(t, func(s *oscal.SystemSecurityPlan) {
		(*component(t, s, compApp).ResponsibleRoles)[0].PartyUuids = &[]string{isso}
	}))
	got := Diff(before, after)
	want := []Change{
		{Op: Removed, Grant: Grant{Role: "system-owner", Party: soParty, Component: compApp}},
		{Op: Added, Grant: Grant{Role: "system-owner", Party: isso, Component: compApp}},
	}
	if len(got) != 2 {
		t.Fatalf("changes %+v", got)
	}
	for i := range want {
		if got[i].Op != want[i].Op || got[i].Grant != want[i].Grant || got[i].Name == "" {
			t.Errorf("change %d: %+v, want %+v, named", i, got[i], want[i])
		}
	}
}

func TestAComponentRoleWidenedToAnotherPartyIsAdded(t *testing.T) {
	got := Diff(mustRead(t, fixtureSSP(t)), mustRead(t, editSSP(t, func(s *oscal.SystemSecurityPlan) {
		(*component(t, s, compApp).ResponsibleRoles)[0].PartyUuids = &[]string{soParty, isso}
	})))
	if len(got) != 1 || got[0].Op != Added || got[0].Party != isso || got[0].Component != compApp {
		t.Errorf("changes %+v", got)
	}
}

func TestARemovedComponentTakesItsGrants(t *testing.T) {
	got := Diff(mustRead(t, fixtureSSP(t)), mustRead(t, editSSP(t, func(s *oscal.SystemSecurityPlan) {
		cs := s.SystemImplementation.Components
		for i := range cs {
			if cs[i].UUID == compApp {
				s.SystemImplementation.Components = append(cs[:i:i], cs[i+1:]...)
				return
			}
		}
	})))
	if len(got) != 1 || got[0].Op != Removed || got[0].Component != compApp {
		t.Errorf("changes %+v", got)
	}
}

// A component role naming no one grants nothing; it is valid OSCAL, so it is
// not refused. Here the change is one grant removed, and no error.
func TestAComponentRoleNamingNoOneGrantsNothing(t *testing.T) {
	after, err := Read([]byte(editSSP(t, func(s *oscal.SystemSecurityPlan) {
		(*component(t, s, compApp).ResponsibleRoles)[0].PartyUuids = nil
	})))
	if err != nil {
		t.Fatalf("a role naming no one was refused: %v", err)
	}
	got := Diff(mustRead(t, fixtureSSP(t)), after)
	if len(got) != 1 || got[0].Op != Removed || got[0].Component != compApp {
		t.Errorf("changes %+v", got)
	}
}

func TestAComponentRoleThatCannotBeReadIsRefused(t *testing.T) {
	for name, edit := range map[string]func(*oscal.ResponsibleRole){
		"empty party-uuid": func(r *oscal.ResponsibleRole) { r.PartyUuids = &[]string{""} },
		"empty role-id":    func(r *oscal.ResponsibleRole) { r.RoleId = "" },
	} {
		body := editSSP(t, func(s *oscal.SystemSecurityPlan) {
			edit(&(*component(t, s, compApp).ResponsibleRoles)[0])
		})
		if _, err := Read([]byte(body)); err == nil {
			t.Errorf("%s: read without error", name)
		}
	}
}
