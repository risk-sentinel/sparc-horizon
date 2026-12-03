package authz

import (
	"testing"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
)

// #161: a system's owner is the party its component's responsible-roles
// names. A person who owns one system, and holds nothing at the boundary,
// sees that system and nothing above it.
func TestAPersonWhoOwnsOneSystemSeesThatSystemOnly(t *testing.T) {
	const owner = "22222222-2222-5222-8222-222222222222"
	ssps := fixtureSSPs(t)
	var ssp *oscal.SystemSecurityPlan
	var comp *oscal.SystemComponent
	for _, s := range ssps {
		for i := range s.SystemImplementation.Components {
			c := &s.SystemImplementation.Components[i]
			if c.ResponsibleRoles != nil && len(*c.ResponsibleRoles) > 0 {
				ssp, comp = s, c
				break
			}
		}
		if comp != nil {
			break
		}
	}
	if comp == nil {
		t.Fatal("no fixture component declares a role")
	}
	*ssp.Metadata.Parties = append(*ssp.Metadata.Parties, oscal.Party{UUID: owner, Type: "person", Name: "One-system owner"})
	rr := *comp.ResponsibleRoles
	rr[0].RoleId = string(tree.SystemOwner)
	rr[0].PartyUuids = &[]string{owner}

	res, err := tree.Build(ssps)
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(res)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Visible(owner, comp.UUID) {
		t.Fatalf("the owner named by %q cannot see it", comp.Title)
	}
	if got := a.Roles(owner, comp.UUID); len(got) != 1 || got[0] != tree.SystemOwner {
		t.Errorf("roles at the system: %v", got)
	}
	if a.Visible(owner, a.parent[comp.UUID]) {
		t.Error("a system's owner can see the boundary above it; roles inherit downward only")
	}
	if a.Visible(comp.UUID, comp.UUID) {
		t.Error("the component itself still holds the role")
	}
}
