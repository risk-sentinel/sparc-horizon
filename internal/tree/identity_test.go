package tree

import (
	"testing"

	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-3"
)

// #156: a party's external-ids name the users who are it, under a trusted
// issuer. These tests build from the fixtures with external-ids planted.

const testIssuer = "https://idp.fixtures.example"

// boundParties is every party metadata.responsible-parties names. System-tier
// bindings are not parties: the component holds the role (componentRoles), so
// there is no one for a subject to identify.
func boundParties(t *testing.T, ssps []*oscal.SystemSecurityPlan) []string {
	t.Helper()
	seen := map[string]bool{}
	var out []string
	for _, ssp := range ssps {
		for _, rp := range responsibleParties(ssp) {
			for _, p := range rp.PartyUuids {
				if !seen[p] {
					seen[p] = true
					out = append(out, p)
				}
			}
		}
	}
	if len(out) < 3 {
		t.Fatalf("only %d bound parties; the fixture changed", len(out))
	}
	return out
}

// setIDs gives party its external-ids in every SSP that declares it.
func setIDs(ssps []*oscal.SystemSecurityPlan, party string, ids ...oscal.PartyExternalIdentifier) {
	for _, ssp := range ssps {
		if ssp.Metadata.Parties == nil {
			continue
		}
		for i := range *ssp.Metadata.Parties {
			p := &(*ssp.Metadata.Parties)[i]
			if p.UUID == party {
				cp := append([]oscal.PartyExternalIdentifier(nil), ids...)
				p.ExternalIds = &cp
			}
		}
	}
}

func subjectFor(party string) oscal.PartyExternalIdentifier {
	return oscal.PartyExternalIdentifier{Scheme: testIssuer, ID: "sub-" + party}
}

// mapped is the fixtures with every role holder given one subject.
func mapped(t *testing.T) ([]*oscal.SystemSecurityPlan, []string) {
	t.Helper()
	ssps := loadSSPs(t)
	parties := boundParties(t, ssps)
	for _, p := range parties {
		setIDs(ssps, p, subjectFor(p))
	}
	return ssps, parties
}

func buildIssuers(t *testing.T, ssps []*oscal.SystemSecurityPlan, issuers ...string) Result {
	t.Helper()
	res, err := BuildWith(ssps, Options{Issuers: issuers})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// Without a trusted issuer nothing is read and nothing is reported, so the
// mock and the golden tree are unchanged by external-ids in a document.
func TestWithoutAnIssuerNoSubjectIsRead(t *testing.T) {
	ssps, _ := mapped(t)
	res := buildIssuers(t, ssps)
	if res.Subjects != nil || len(res.Findings) != 0 {
		t.Errorf("subjects %v, findings %+v", res.Subjects, res.Findings)
	}
}

func TestEveryRoleHolderResolvesToItsOwnSubject(t *testing.T) {
	ssps, parties := mapped(t)
	res := buildIssuers(t, ssps, testIssuer)
	if len(res.Findings) != 0 {
		t.Fatalf("findings %+v", res.Findings)
	}
	if len(res.Subjects) != len(parties) {
		t.Fatalf("%d parties with subjects, want %d", len(res.Subjects), len(parties))
	}
	for _, p := range parties {
		got := res.Subjects[p]
		if len(got) != 1 || got[0] != (Subject{Issuer: testIssuer, Sub: "sub-" + p}) {
			t.Errorf("party %s: %v", p, got)
		}
	}
}

// The fixtures carry no external-ids, which is what a SPARC export carries
// until sparc#1422: every role holder is reported, none is guessed.
func TestRoleHoldersWithNoSubjectAreReported(t *testing.T) {
	ssps := loadSSPs(t)
	parties := boundParties(t, ssps)
	res := buildIssuers(t, ssps, testIssuer)
	if got := kinds(res)[FindingUnmappedParty]; got != len(parties) {
		t.Errorf("%d unmapped-party findings, want %d", got, len(parties))
	}
	if len(res.Subjects) != 0 {
		t.Errorf("subjects %v", res.Subjects)
	}
}

// An issuer is matched exactly: a trailing slash is another, untrusted issuer,
// and a scheme that is not an issuer at all is ignored.
func TestOnlyATrustedIssuerExactlyAsWrittenCounts(t *testing.T) {
	ssps := loadSSPs(t)
	parties := boundParties(t, ssps)
	setIDs(ssps, parties[0], oscal.PartyExternalIdentifier{Scheme: testIssuer + "/", ID: "sub-a"})
	setIDs(ssps, parties[1], oscal.PartyExternalIdentifier{Scheme: "http://fedramp.gov/ns/oscal", ID: "sub-b"})
	setIDs(ssps, parties[2], oscal.PartyExternalIdentifier{Scheme: testIssuer, ID: ""})
	res := buildIssuers(t, ssps, testIssuer)
	for _, p := range parties[:3] {
		if _, ok := res.Subjects[p]; ok {
			t.Errorf("party %s resolved through an untrusted or empty identifier: %v", p, res.Subjects[p])
		}
	}
}

func TestASubjectTwoPartiesClaimIdentifiesNeither(t *testing.T) {
	ssps, parties := mapped(t)
	shared := subjectFor(parties[0])
	setIDs(ssps, parties[1], shared)
	res := buildIssuers(t, ssps, testIssuer)
	k := kinds(res)
	if k[FindingSubjectConflict] != 1 || k[FindingUnmappedParty] != 2 {
		t.Errorf("findings %+v", res.Findings)
	}
	for _, p := range parties[:2] {
		if _, ok := res.Subjects[p]; ok {
			t.Errorf("party %s kept the contested subject", p)
		}
	}
}

// A party bound in two SSPs that disagree about who it is keeps no subject.
func TestAPartyDeclaredDifferentlyInTwoSSPsKeepsNone(t *testing.T) {
	ssps, parties := mapped(t)
	party := parties[0]
	var home, other *oscal.SystemSecurityPlan
	var declared oscal.Party
	for _, ssp := range ssps {
		for _, p := range *ssp.Metadata.Parties {
			if p.UUID == party {
				home, declared = ssp, p
			}
		}
	}
	for _, ssp := range ssps {
		if ssp != home {
			other = ssp
			break
		}
	}
	// Bind the same party in a second SSP, as an ISSO, with another subject.
	declared.ExternalIds = &[]oscal.PartyExternalIdentifier{{Scheme: testIssuer, ID: "someone-else"}}
	*other.Metadata.Parties = append(*other.Metadata.Parties, declared)
	*other.Metadata.ResponsibleParties = append(*other.Metadata.ResponsibleParties,
		oscal.ResponsibleParty{RoleId: string(ISSO), PartyUuids: []string{party}})

	res := buildIssuers(t, ssps, testIssuer)
	k := kinds(res)
	if k[FindingSubjectDrift] != 1 || k[FindingUnmappedParty] != 1 {
		t.Errorf("findings %+v", res.Findings)
	}
	if _, ok := res.Subjects[party]; ok {
		t.Errorf("the drifted party kept %v", res.Subjects[party])
	}
}

// The order the SSPs are read in must not change who a subject identifies.
func TestSubjectsDoNotDependOnLoadOrder(t *testing.T) {
	ssps, parties := mapped(t)
	setIDs(ssps, parties[1], subjectFor(parties[0]))
	a := buildIssuers(t, ssps, testIssuer)
	rev := make([]*oscal.SystemSecurityPlan, len(ssps))
	for i, s := range ssps {
		rev[len(ssps)-1-i] = s
	}
	b := buildIssuers(t, rev, testIssuer)
	if len(a.Subjects) != len(b.Subjects) {
		t.Fatalf("%d vs %d parties resolved", len(a.Subjects), len(b.Subjects))
	}
	for p, s := range a.Subjects {
		if len(b.Subjects[p]) != len(s) || b.Subjects[p][0] != s[0] {
			t.Errorf("party %s: %v forward, %v reversed", p, s, b.Subjects[p])
		}
	}
}

// The same subjects in another order, in a second SSP, are not drift.
func TestAPartyListingItsSubjectsInAnotherOrderIsNotDrift(t *testing.T) {
	ssps, parties := mapped(t)
	party := parties[0]
	a := oscal.PartyExternalIdentifier{Scheme: testIssuer, ID: "a"}
	z := oscal.PartyExternalIdentifier{Scheme: testIssuer, ID: "z"}
	setIDs(ssps, party, a, z)
	var declared oscal.Party
	var home *oscal.SystemSecurityPlan
	for _, ssp := range ssps {
		for _, p := range *ssp.Metadata.Parties {
			if p.UUID == party {
				home, declared = ssp, p
			}
		}
	}
	for _, other := range ssps {
		if other == home {
			continue
		}
		declared.ExternalIds = &[]oscal.PartyExternalIdentifier{z, a}
		*other.Metadata.Parties = append(*other.Metadata.Parties, declared)
		*other.Metadata.ResponsibleParties = append(*other.Metadata.ResponsibleParties,
			oscal.ResponsibleParty{RoleId: string(ISSO), PartyUuids: []string{party}})
		break
	}
	res := buildIssuers(t, ssps, testIssuer)
	if len(res.Findings) != 0 || len(res.Subjects[party]) != 2 {
		t.Errorf("findings %+v, subjects %v", res.Findings, res.Subjects[party])
	}
}

// #161: a person who holds a role only at a system is a role holder too, so
// identity covers them: with no subject, they are reported.
func TestASystemOnlyOwnerIsIdentityChecked(t *testing.T) {
	const owner = "22222222-2222-5222-8222-222222222222"
	ssps, _ := mapped(t)
	ssp, comp := firstRoleComponent(t, ssps)
	*ssp.Metadata.Parties = append(*ssp.Metadata.Parties, oscal.Party{UUID: owner, Type: "person", Name: "One-system owner"})
	(*comp.ResponsibleRoles)[0].PartyUuids = &[]string{owner}
	res := buildIssuers(t, ssps, testIssuer)
	k := kinds(res)
	if k[FindingUnmappedParty] != 1 || len(res.Findings) != 1 {
		t.Errorf("findings %+v", res.Findings)
	}
}
