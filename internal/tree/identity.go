package tree

import (
	"slices"
	"sort"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"
)

// identities collects, for each party holding a role, the subjects its
// external-ids name under a trusted issuer (#156).
//
// A party is declared once per SSP, so the same party is read once for each
// SSP it holds a role in, and the declarations have to agree. Where they do
// not, or where two parties claim one subject, the subject is dropped rather
// than resolved to whichever document was read first: an authorization
// decision must not depend on load order.
type identities struct {
	issuers map[string]bool
	seen    map[string][]Subject // party UUID -> the subjects first declared
	first   map[string]string    // party UUID -> the SSP that declared them
	drifted map[string]bool
	order   []string
}

func newIdentities(issuers []string) *identities {
	ids := &identities{
		issuers: map[string]bool{},
		seen:    map[string][]Subject{},
		first:   map[string]string{},
		drifted: map[string]bool{},
	}
	for _, iss := range issuers {
		ids.issuers[iss] = true
	}
	return ids
}

func (ids *identities) enabled() bool { return len(ids.issuers) > 0 }

// subjectsOf reads a party's external-ids, keeping only trusted issuers, as
// written: an issuer is matched exactly, never normalised, so a scheme that
// differs by a trailing slash is a different, untrusted issuer.
func (ids *identities) subjectsOf(p oscal.Party) []Subject {
	var out []Subject
	if p.ExternalIds != nil {
		for _, e := range *p.ExternalIds {
			if ids.issuers[e.Scheme] && e.ID != "" {
				out = append(out, Subject{Issuer: e.Scheme, Sub: e.ID})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Issuer != out[j].Issuer {
			return out[i].Issuer < out[j].Issuer
		}
		return out[i].Sub < out[j].Sub
	})
	return slices.Compact(out)
}

// sawParty records a party that holds a role in the SSP src.
func (b *builder) sawParty(p oscal.Party, src string) {
	ids := b.ids
	if !ids.enabled() {
		return
	}
	subs := ids.subjectsOf(p)
	prev, ok := ids.seen[p.UUID]
	if !ok {
		ids.seen[p.UUID] = subs
		ids.first[p.UUID] = src
		ids.order = append(ids.order, p.UUID)
		return
	}
	if !slices.Equal(prev, subs) && !ids.drifted[p.UUID] {
		ids.drifted[p.UUID] = true
		b.note(FindingSubjectDrift, src,
			"party %s declares different external-ids here than in %s; it is given none", p.UUID, ids.first[p.UUID])
	}
}

// resolveSubjects returns party UUID -> subjects for every role-holding party
// left with at least one, and reports the parties left with none.
//
// NIST: AC-2 — who holds a role is a consequence of the documents: a subject
// identifies a party only where the documents say so, and only one party.
func (b *builder) resolveSubjects() map[string][]Subject {
	if !b.ids.enabled() {
		return nil
	}
	conflicted := b.conflictedSubjects()
	out := map[string][]Subject{}
	for _, party := range b.ids.order {
		keep := b.ids.usable(party, conflicted)
		if len(keep) == 0 {
			b.note(FindingUnmappedParty, b.ids.first[party],
				"party %s holds a role and no subject from a trusted issuer identifies it, so no one signed in can exercise it", party)
			continue
		}
		out[party] = keep
	}
	return out
}

// conflictedSubjects returns, and reports, every subject more than one party
// claims. A drifted party claims nothing: it has already lost its subjects.
func (b *builder) conflictedSubjects() map[Subject]bool {
	ids := b.ids
	claims := map[Subject][]string{}
	for _, party := range ids.order {
		for _, s := range ids.usable(party, nil) {
			claims[s] = append(claims[s], party)
		}
	}
	conflicted := map[Subject]bool{}
	for _, s := range sortedSubjects(claims) {
		if parties := claims[s]; len(parties) > 1 {
			conflicted[s] = true
			b.note(FindingSubjectConflict, ids.first[parties[0]],
				"subject %s from %s is claimed by parties %v; it identifies none of them", s.Sub, s.Issuer, parties)
		}
	}
	return conflicted
}

// usable is the subjects a party keeps: none if it drifted, and none that is
// conflicted.
func (ids *identities) usable(party string, conflicted map[Subject]bool) []Subject {
	if ids.drifted[party] {
		return nil
	}
	var keep []Subject
	for _, s := range ids.seen[party] {
		if !conflicted[s] {
			keep = append(keep, s)
		}
	}
	return keep
}

func sortedSubjects(m map[Subject][]string) []Subject {
	out := make([]Subject, 0, len(m))
	for s := range m {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Issuer != out[j].Issuer {
			return out[i].Issuer < out[j].Issuer
		}
		return out[i].Sub < out[j].Sub
	})
	return out
}
