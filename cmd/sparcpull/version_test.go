package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// -version needs no -url, -token-file or -out: an operator checks a
// downloaded binary before configuring it (#165).
func TestVersionNeedsNoOtherFlags(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{"-version"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}
	for _, want := range []string{"sparcpull ", "commit: ", "go: ", "fips140 module: ", "fips140 mode: "} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("-version output missing %q:\n%s", want, out.String())
		}
	}
	if errb.Len() != 0 {
		t.Errorf("-version wrote to stderr: %q", errb.String())
	}
}
