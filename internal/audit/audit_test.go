package audit

import (
	"strings"
	"testing"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
)

// Horizons are the buckets plus every decision date, sorted, without repeats.
func TestHorizonsAddDecisionDates(t *testing.T) {
	today := time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)
	ssp := []byte(`{"system-security-plan":{"metadata":{"props":[
		{"name":"next-decision-date","ns":"https://sparc.risk-sentinel.org/ns","value":"2026-12-01"},
		{"name":"next-decision-date","ns":"https://sparc.risk-sentinel.org/ns","value":"2026-10-22"},
		{"name":"next-decision-date","ns":"https://example.com/other","value":"2027-01-01"},
		{"name":"next-decision-date","ns":"https://sparc.risk-sentinel.org/ns","value":"not a date"}]}}}`)
	got := horizons(today, map[string][]byte{"oscal/ssp.json": ssp, "oscal/ar.json": []byte(`{"assessment-results":{}}`)})
	want := []string{"2026-10-15", "2026-10-22", "2026-10-29", "2026-11-14", "2026-12-01"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i, w := range want {
		if got[i].Format("2006-01-02") != w {
			t.Errorf("[%d] = %s, want %s", i, got[i].Format("2006-01-02"), w)
		}
	}
}

func TestNodesOfWalksTheTree(t *testing.T) {
	root := &tree.Node{ID: "o", NodeType: tree.Organization, Children: []*tree.Node{
		{ID: "b1", NodeType: tree.Boundary, Children: []*tree.Node{{ID: "s1", NodeType: tree.System}}},
		{ID: "b2", NodeType: tree.Boundary},
	}}
	if got := nodesOf(root, ""); len(got) != 4 || got[0] != "o" || got[2] != "s1" {
		t.Errorf("every node: %v", got)
	}
	if got := nodesOf(root, tree.Boundary); len(got) != 2 || got[1] != "b2" {
		t.Errorf("boundaries: %v", got)
	}
	if nodeType(root, "s1") != tree.System || nodeType(root, "zz") != "" || nodesOf(nil, "") != nil {
		t.Error("nodeType or a nil tree")
	}
}

func TestEmptyNamesEveryDimension(t *testing.T) {
	if got := (Report{Personas: 1}).Empty(); len(got) != 5 || got[0] != "boundaries" {
		t.Errorf("%v", got)
	}
	if clip(make([]byte, 400))[300:] != "…" {
		t.Error("clip does not shorten")
	}
}

// A ledger head on an export is checked for shape and set aside; the rest
// must still be exactly an export.
func TestTheLedgerHeadIsSetAsideNotRecomputed(t *testing.T) {
	hash := strings.Repeat("ab", 32)
	plain := `{"boundary":"b","documents":[{"model":"system-security-plan","href":"/oscal/s.json","sha256":"` + hash + `"}]}` + "\n"
	withHead := strings.TrimSuffix(plain, "}\n") + `,"ledger":{"ledger-id":"l","seq":3,"hash":"` + hash + `"}}` + "\n"
	a := &auditor{}
	got, err := a.setHeadAside([]byte(withHead))
	if err != nil || string(got) != plain || len(a.report.Heads) != 1 {
		t.Fatalf("set aside: %q %v %v", got, err, a.report.Heads)
	}
	if got, _ := a.setHeadAside([]byte(plain)); string(got) != plain {
		t.Error("an export without a head was changed")
	}
	bad := strings.Replace(withHead, `"seq":3`, `"seq":-1`, 1)
	if _, err := a.setHeadAside([]byte(bad)); err == nil {
		t.Error("a malformed head was accepted")
	}
	extra := strings.Replace(withHead, `"boundary":"b"`, `"boundary":"b","extra":1`, 1)
	if got, _ := a.setHeadAside([]byte(extra)); string(got) == plain {
		t.Error("an unexpected member was dropped instead of failing the comparison")
	}
}
