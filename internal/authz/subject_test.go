package authz

import (
	"testing"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
)

// #156: a signed-in subject resolves to the party the documents say it is,
// and to nothing otherwise. The tree's own subject rules are tested in
// internal/tree; these take a Result as given, including one built by hand.

const iss = "https://idp.fixtures.example"

func withSubjects(t *testing.T, subjects map[string][]tree.Subject) *Authorizer {
	t.Helper()
	res := treeResult(t)
	res.Subjects = subjects
	a, err := New(res)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestASubjectResolvesToItsPartyAndThatPartysAuthority(t *testing.T) {
	a := withSubjects(t, map[string][]tree.Subject{aoODS: {{Issuer: iss, Sub: "ao"}}})
	party, ok := a.Party(iss, "ao")
	if !ok || party != aoODS {
		t.Fatalf("Party = %q, %v; want %s", party, ok, aoODS)
	}
	// The resolved party carries the AO's inherited visibility, end to end.
	if !a.Visible(party, findNode(t, a, identitySSPQ).ID) {
		t.Error("the subject's party cannot see what the AO sees")
	}
}

func TestAnUnknownOrIncompleteSubjectResolvesToNobody(t *testing.T) {
	a := withSubjects(t, map[string][]tree.Subject{aoODS: {{Issuer: iss, Sub: "ao"}}})
	for name, c := range map[string][2]string{
		"unknown subject":       {iss, "someone"},
		"another issuer":        {"https://other.example", "ao"},
		"issuer with a slash":   {iss + "/", "ao"},
		"empty subject":         {iss, ""},
		"empty issuer":          {"", "ao"},
		"subject as the issuer": {"ao", iss},
	} {
		if p, ok := a.Party(c[0], c[1]); ok {
			t.Errorf("%s resolved to %s", name, p)
		}
	}
}

// A hand-built Result can carry a subject two parties claim; the tree never
// produces one, and the authorizer refuses it anyway, in either order.
func TestASubjectTwoPartiesClaimResolvesToNeither(t *testing.T) {
	shared := tree.Subject{Issuer: iss, Sub: "shared"}
	a := withSubjects(t, map[string][]tree.Subject{
		aoODS:       {shared},
		soODSPortal: {shared, {Issuer: iss, Sub: "so"}},
	})
	if p, ok := a.Party(iss, "shared"); ok {
		t.Errorf("a contested subject resolved to %s", p)
	}
	if p, ok := a.Party(iss, "so"); !ok || p != soODSPortal {
		t.Errorf("an uncontested subject of the same party: %q, %v", p, ok)
	}
}

func TestNoSubjectsMeansNoOneResolves(t *testing.T) {
	a := authorizer(t)
	if p, ok := a.Party(iss, "ao"); ok {
		t.Errorf("resolved %s with no subjects", p)
	}
}
