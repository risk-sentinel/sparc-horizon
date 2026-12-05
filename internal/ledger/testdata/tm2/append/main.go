// An overlay holding a Reader tries to append. This must not compile (TM-2).
package main

import (
	"context"

	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
)

func main() {
	var r *ledger.Reader
	_, _ = r.Append(context.Background(), nil)
}
