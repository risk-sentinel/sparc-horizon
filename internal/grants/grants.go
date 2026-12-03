// Package grants reads the role grants an SSP declares and says how two sets
// of them differ (#155).
//
// Horizon derives authority from metadata.responsible-parties, so an SSP edit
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
	"sort"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"
)

// Grant is one role held by one party, as responsible-parties declares it.
type Grant struct {
	Role  string `json:"role"`
	Party string `json:"party"`
}

// Set is the grants one SSP declares. The zero Set is an SSP that declares
// none, which is also what a document that does not exist yet declares.
type Set struct {
	grants map[Grant]bool
	names  map[string]string
}

// Len is the number of distinct grants.
func (s Set) Len() int { return len(s.grants) }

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
	s := Set{grants: map[Grant]bool{}, names: map[string]string{}}
	if ssp.Metadata.Parties != nil {
		for _, p := range *ssp.Metadata.Parties {
			s.names[p.UUID] = p.Name
		}
	}
	if ssp.Metadata.ResponsibleParties == nil {
		return s, nil
	}
	for i, rp := range *ssp.Metadata.ResponsibleParties {
		if rp.RoleId == "" {
			return Set{}, fmt.Errorf("grants: responsible-parties[%d] has no role-id", i)
		}
		if len(rp.PartyUuids) == 0 {
			return Set{}, fmt.Errorf("grants: responsible-parties[%d] (%s) names no party", i, rp.RoleId)
		}
		for _, party := range rp.PartyUuids {
			if party == "" {
				return Set{}, fmt.Errorf("grants: responsible-parties[%d] (%s) has an empty party-uuid", i, rp.RoleId)
			}
			s.grants[Grant{Role: rp.RoleId, Party: party}] = true
		}
	}
	return s, nil
}

// Op says which way a grant changed.
type Op string

// The two directions. A role moved from one party to another is one of each,
// because that is two privilege changes: one party loses it, another gains it.
const (
	Added   Op = "added"
	Removed Op = "removed"
)

// Change is one grant that one set holds and the other does not. Name is the
// party's name from whichever document declares the grant, for a reader; the
// party UUID is what identifies it.
type Change struct {
	Op Op `json:"op"`
	Grant
	Name string `json:"name,omitempty"`
}

// Diff returns the grants after holds that before does not (added) and the
// reverse (removed), removed first, each ordered by role and then party.
// A party's name changing is not a grant change: the grant is to the party.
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
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Op != b.Op {
			return a.Op == Removed
		}
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		return a.Party < b.Party
	})
	return out
}
