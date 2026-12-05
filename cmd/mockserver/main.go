// Command mockserver serves API v0 over a folder of OSCAL documents, with no
// ledger and no sign-in. It is `horizon mock` under its old name, kept so
// existing scripts keep working (#19, P2-4); internal/mock is the server.
package main

import (
	"os"

	"github.com/risk-sentinel/sparc-horizon/internal/mock"
)

func main() { os.Exit(mock.Main("mockserver", os.Args[1:], os.Stdout, os.Stderr)) }
