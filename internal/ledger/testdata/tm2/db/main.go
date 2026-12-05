// An overlay holding a Reader reaches for its database to write directly.
// This must not compile (TM-2).
package main

import "github.com/risk-sentinel/sparc-horizon/internal/ledger"

func main() {
	var r ledger.Reader
	_ = r.db
}
