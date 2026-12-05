// The control: the same shape through a Writer compiles. Without it, the two
// refusals could be failing for a reason that has nothing to do with TM-2.
package main

import (
	"context"

	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
)

func main() {
	var w *ledger.Writer
	_, _ = w.Append(context.Background(), nil)
	_ = w.Reader()
}
