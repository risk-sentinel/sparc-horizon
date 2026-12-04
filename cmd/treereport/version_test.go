package main

import (
	"bytes"
	"strings"
	"testing"
)

// -version needs no DIR argument (#165).
func TestVersionNeedsNoDir(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"-version"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}
	for _, want := range []string{"treereport ", "commit: ", "go: ", "fips140 module: ", "fips140 mode: "} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("-version output missing %q:\n%s", want, out.String())
		}
	}
}
