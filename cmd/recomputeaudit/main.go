// Command recomputeaudit audits a running Horizon server: every answer it
// gives must recompute, byte for byte, from the OSCAL its exports carry
// (internal/audit, docs/09-acceptance.md). CI runs it against the image that
// ships, over the fixtures and over NIST's example set (container.yml), and it
// is a required check (#19, P2-2).
//
//	go run ./cmd/recomputeaudit -url http://127.0.0.1:8080
//	go run ./cmd/recomputeaudit -url http://127.0.0.1:8081 -today 2023-06-15 -role-alias owner=system-owner
//
// It exits 1 on any disagreement, and on a run that compared nothing in some
// dimension: an audit that read no cells says nothing about cells.
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/risk-sentinel/sparc-horizon/internal/audit"
	"github.com/risk-sentinel/sparc-horizon/internal/tree"
	"github.com/risk-sentinel/sparc-horizon/internal/version"
	"github.com/risk-sentinel/sparc-horizon/internal/view"
)

// maxShown caps the disagreements printed; the count is always printed.
const maxShown = 50

func main() {
	base := flag.String("url", "http://127.0.0.1:8080", "the server to audit")
	today := flag.String("today", "", "first horizon, YYYY-MM-DD; today (UTC) when empty. Use the server's -horizon if it has one")
	timeout := flag.Duration("timeout", 5*time.Minute, "give up after this long")
	aliases := view.RoleAliases{}
	flag.Var(aliases, "role-alias", "the server's -role-alias, e.g. owner=system-owner (repeatable)")
	showVersion := flag.Bool("version", false, "print the version, commit and FIPS 140-3 mode, then exit")
	flag.Parse()
	if *showVersion {
		fmt.Print(version.Read("recomputeaudit"))
		return
	}
	os.Exit(run(*base, *today, *timeout, aliases))
}

func run(base, today string, timeout time.Duration, aliases view.RoleAliases) int {
	y, m, d := time.Now().UTC().Date()
	start, err := view.ParseHorizon(today, time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
	if err != nil {
		fmt.Fprintf(os.Stderr, "recomputeaudit: -today: %v\n", err)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	r, err := audit.Run(ctx, audit.Options{
		Base: strings.TrimRight(base, "/"), Today: start,
		RoleAliases: map[string]tree.Role(aliases), HTTP: &http.Client{Timeout: 30 * time.Second},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "recomputeaudit: %v\n", err)
		return 1
	}
	fmt.Printf("Audited %s from %s: %d personas, %d boundaries, %d documents, %d dates, %d nodes, %d cells, %d chains; %d answers compared.\n",
		base, start.Format(view.DateLayout), r.Personas, r.Boundaries, r.Documents, r.Dates, r.Nodes, r.Cells, r.Chains, r.Compared)
	switch len(r.Heads) {
	case 0:
		fmt.Println("No ledger head stated: a server without a ledger.")
	case 1:
		fmt.Printf("Every export stated ledger head %s.\n", r.Heads[0])
	default:
		fmt.Printf("The exports stated %d ledger heads: the ledger moved during the run.\n", len(r.Heads))
	}
	rc := 0
	if empty := r.Empty(); len(empty) > 0 {
		fmt.Printf("FAIL — compared nothing for: %s. An audit that read nothing proves nothing.\n", strings.Join(empty, ", "))
		rc = 1
	}
	if n := len(r.Mismatches); n > 0 {
		fmt.Printf("FAIL — %d answer(s) do not recompute from the exports:\n", n)
		for i, mm := range r.Mismatches {
			if i == maxShown {
				fmt.Printf("  … and %d more\n", n-maxShown)
				break
			}
			fmt.Println("  " + mm.String())
		}
		rc = 1
	}
	if rc == 0 {
		fmt.Println("PASS — every answer recomputes, byte for byte, from the documents the exports carry.")
	}
	return rc
}
