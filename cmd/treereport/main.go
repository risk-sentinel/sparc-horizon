// Command treereport lists what in a folder of OSCAL documents did not read
// or join (#149, P1 task 6): the tree builder's findings, documents placed by
// a fallback or not at all, and files that are not readable OSCAL.
//
//	sparcpull -url https://sparc.example.gov -token-file ~/.config/sparc/token -out ./my-oscal
//	treereport ./my-oscal
//
// It reads the folder exactly as mockserver -dir does, through view.LoadFS and
// view.New with the same -role-alias flags, so the report and the server
// cannot disagree about one folder. It writes nothing: the folder belongs to
// sparcpull. Like sparcpull, it reads demo input and verifies no signature;
// ingestion is TM-1's, in P2.
//
// With -issuer, each role holder's party external-ids under that OIDC issuer
// are checked, and a role holder no subject identifies is reported (#156).
//
// Exit status: 0 when nothing is wrong, 1 when anything is (informational
// tree findings do not count), 2 on a usage error or a folder that cannot be
// read as a set.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/version"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// report is the -json output. Findings are the tree builder's, typed by kind;
// problems are every other stage's.
type report struct {
	Summary  string         `json:"summary"`
	Counts   map[string]int `json:"counts"`
	Failing  int            `json:"failing"`
	Findings []view.Problem `json:"findings"`
	Problems []view.Problem `json:"problems"`
}

func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("treereport", flag.ContinueOnError)
	fl.SetOutput(stderr)
	asJSON := fl.Bool("json", false, "write the report as JSON")
	aliases := view.RoleAliases{}
	fl.Var(aliases, "role-alias", "map a document role-id onto a contract role, e.g. owner=system-owner (repeatable)")
	var issuers view.Issuers
	fl.Var(&issuers, "issuer", "a trusted OIDC issuer URL; party external-ids under it identify users, and role holders no subject identifies are reported (repeatable)")
	showVersion := fl.Bool("version", false, "print the version, commit and FIPS 140-3 mode, then exit")
	fl.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "usage: treereport [-version] [-json] [-role-alias doc-role=contract-role ...] [-issuer URL ...] DIR")
		fl.PrintDefaults()
	}
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		_, _ = fmt.Fprint(stdout, version.Read("treereport"))
		return 0
	}
	if fl.NArg() != 1 {
		fl.Usage()
		return 2
	}

	r, err := build(fl.Arg(0), view.Options{RoleAliases: aliases, Issuers: issuers})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "treereport:", err)
		return 2
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			_, _ = fmt.Fprintln(stderr, "treereport:", err)
			return 2
		}
	} else {
		writeTable(stdout, r)
	}
	if r.Failing > 0 {
		return 1
	}
	return 0
}

// build reads dir through an os.Root, so nothing under it reaches outside.
func build(dir string, opts view.Options) (report, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return report{}, err
	}
	defer func() { _ = root.Close() }()
	set, err := view.LoadFS(root.FS())
	if err != nil {
		return report{}, err
	}
	v, err := view.New(set, opts)
	if err != nil {
		// No SSP, or no federation party: there is no tree to report on.
		// What did load is still worth seeing, so the load problems go with
		// the error.
		for _, p := range set.Problems {
			err = fmt.Errorf("%w\n  %s: %s: %s", err, p.Path, p.Stage, p.Detail)
		}
		return report{}, err
	}
	r := report{Summary: v.Summary(), Counts: map[string]int{}, Findings: []view.Problem{}, Problems: []view.Problem{}}
	for _, p := range v.Problems() {
		r.Counts[p.Stage]++
		if p.Stage == view.StageTree {
			r.Findings = append(r.Findings, p)
		} else {
			r.Problems = append(r.Problems, p)
		}
		if !tree.Informational(p.Kind) {
			r.Failing++
		}
	}
	return r, nil
}

func writeTable(w io.Writer, r report) {
	_, _ = fmt.Fprintln(w, r.Summary)
	if len(r.Findings)+len(r.Problems) == 0 {
		_, _ = fmt.Fprintln(w, "nothing failed to read or join")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "STAGE\tKIND\tSOURCE\tDETAIL")
	for _, p := range append(append([]view.Problem{}, r.Findings...), r.Problems...) {
		kind := p.Kind
		if kind == "" {
			kind = "-"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", p.Stage, kind, p.Path, p.Detail)
	}
	_ = tw.Flush()
	_, _ = fmt.Fprintf(w, "%d tree finding(s), %d other problem(s); %d count against the folder\n",
		len(r.Findings), len(r.Problems), r.Failing)
}
