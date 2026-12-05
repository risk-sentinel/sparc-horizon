// Package grants reads the role grants an SSP declares and says how two sets
// of them differ (#155, #166).
//
// Horizon derives authority from metadata.responsible-parties, and at the
// system tier from each component's responsible-roles (#161), so an SSP edit
// can be a privilege grant. TM-1 requires such a change to be reviewable on
// its own, apart from content edits; this package is the detector the P2
// ledger event will consume. It decodes exactly as internal/view does, into
// go-oscal's 1.2.3 types, and reads exactly what internal/tree binds roles
// from, so the detector and the tree cannot disagree about what a grant is.
package grants

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"
)

// Grant is one role held by one party. Component is the component whose
// responsible-roles declares it, or empty for metadata.responsible-parties:
// the same party holding the same role at two systems is two grants.
type Grant struct {
	Role      string `json:"role"`
	Party     string `json:"party"`
	Component string `json:"component,omitempty"`
}

// Set is the grants one SSP declares. The zero Set is an SSP that declares
// none, which is also what a document that does not exist yet declares.
type Set struct {
	grants map[Grant]bool
	names  map[string]string
	// ids is party UUID -> its external-ids, as "scheme id" sorted. Who a
	// party is decides who holds its grants (#156, option a).
	ids map[string][]string
}

// Len is the number of distinct grants.
func (s Set) Len() int { return len(s.grants) }

// List is every grant, ordered by role, then party, then component.
func (s Set) List() []Grant {
	out := make([]Grant, 0, len(s.grants))
	for g := range s.grants {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		if a.Party != b.Party {
			return a.Party < b.Party
		}
		return a.Component < b.Component
	})
	return out
}

// Name is the party's name as this SSP gives it, or empty.
func (s Set) Name(party string) string { return s.names[party] }

// ErrNotSSP is returned for a document with no system-security-plan.
var ErrNotSSP = errors.New("grants: not an SSP")

// Read returns the grants an SSP declares. An entry with an empty role-id or
// party-uuid is refused rather than skipped: a grant that cannot be read
// cannot be compared, and skipping it would hide exactly the change this
// package exists to show.
func Read(b []byte) (Set, error) {
	var doc oscal.OscalCompleteSchema
	if err := json.Unmarshal(b, &doc); err != nil {
		return Set{}, fmt.Errorf("grants: %w", err)
	}
	ssp := doc.SystemSecurityPlan
	if ssp == nil {
		return Set{}, ErrNotSSP
	}
	s := Set{grants: map[Grant]bool{}, names: map[string]string{}, ids: map[string][]string{}}
	if ssp.Metadata.Parties != nil {
		for _, p := range *ssp.Metadata.Parties {
			s.addParty(p)
		}
	}
	if ssp.Metadata.ResponsibleParties != nil {
		for i, rp := range *ssp.Metadata.ResponsibleParties {
			if err := s.addGrants(i, rp); err != nil {
				return Set{}, err
			}
		}
	}
	for _, c := range ssp.SystemImplementation.Components {
		if err := s.addComponentGrants(c); err != nil {
			return Set{}, err
		}
	}
	return s, nil
}

// addComponentGrants records the grants one component's responsible-roles
// declares (#166), the system tier's source since #161. An entry naming no
// party grants nothing and is valid OSCAL, so it is not refused: there is
// nothing to compare. The tree reports it as unheld-role. An entry with an
// empty role-id or an empty party-uuid is refused, as in responsible-parties.
func (s Set) addComponentGrants(c oscal.SystemComponent) error {
	if c.ResponsibleRoles == nil {
		return nil
	}
	for i, rr := range *c.ResponsibleRoles {
		if rr.RoleId == "" {
			return fmt.Errorf("grants: component %s responsible-roles[%d] has no role-id", c.UUID, i)
		}
		if rr.PartyUuids == nil {
			continue
		}
		for _, party := range *rr.PartyUuids {
			if party == "" {
				return fmt.Errorf("grants: component %s responsible-roles[%d] (%s) has an empty party-uuid", c.UUID, i, rr.RoleId)
			}
			s.grants[Grant{Role: rr.RoleId, Party: party, Component: c.UUID}] = true
		}
	}
	return nil
}

// addParty records a party's name and its external-ids, as "scheme id" sorted.
func (s Set) addParty(p oscal.Party) {
	s.names[p.UUID] = p.Name
	if p.ExternalIds == nil {
		return
	}
	for _, e := range *p.ExternalIds {
		s.ids[p.UUID] = append(s.ids[p.UUID], e.Scheme+" "+e.ID)
	}
	sort.Strings(s.ids[p.UUID])
}

// addGrants records one responsible-parties entry, the i-th, or refuses it.
func (s Set) addGrants(i int, rp oscal.ResponsibleParty) error {
	if rp.RoleId == "" {
		return fmt.Errorf("grants: responsible-parties[%d] has no role-id", i)
	}
	if len(rp.PartyUuids) == 0 {
		return fmt.Errorf("grants: responsible-parties[%d] (%s) names no party", i, rp.RoleId)
	}
	for _, party := range rp.PartyUuids {
		if party == "" {
			return fmt.Errorf("grants: responsible-parties[%d] (%s) has an empty party-uuid", i, rp.RoleId)
		}
		s.grants[Grant{Role: rp.RoleId, Party: party}] = true
	}
	return nil
}

// Op says which way a grant changed.
type Op string

// The two directions, and a third. A role moved from one party to another is
// one removed and one added, because that is two privilege changes: one party
// loses it, another gains it. Repointed is a party that keeps its role while
// its external-ids change: the grant is unchanged on paper, and a different
// person now holds it.
const (
	Added     Op = "added"
	Removed   Op = "removed"
	Repointed Op = "repointed"
)

// Change is one grant that one set holds and the other does not. Name is the
// party's name from whichever document declares the grant, for a reader; the
// party UUID is what identifies it.
type Change struct {
	Op Op `json:"op"`
	Grant
	Name string `json:"name,omitempty"`
}

// Diff returns the grants after holds that before does not (added), the
// reverse (removed), and the grants both hold whose party's external-ids
// changed (repointed): removed, repointed, added, each ordered by role, then
// party, then component. A party's name changing is not a grant change: the grant is to
// the party, and the external-ids say who that is.
func Diff(before, after Set) []Change {
	var out []Change
	for g := range before.grants {
		if !after.grants[g] {
			out = append(out, Change{Op: Removed, Grant: g, Name: before.names[g.Party]})
		}
	}
	for g := range after.grants {
		if !before.grants[g] {
			out = append(out, Change{Op: Added, Grant: g, Name: after.names[g.Party]})
		} else if !slices.Equal(before.ids[g.Party], after.ids[g.Party]) {
			out = append(out, Change{Op: Repointed, Grant: g, Name: after.names[g.Party]})
		}
	}
	rank := map[Op]int{Removed: 0, Repointed: 1, Added: 2}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Op != b.Op {
			return rank[a.Op] < rank[b.Op]
		}
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		if a.Party != b.Party {
			return a.Party < b.Party
		}
		return a.Component < b.Component
	})
	return out
}
