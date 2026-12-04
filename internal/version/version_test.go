package version

import (
	"crypto/fips140"
	"runtime"
	"strings"
	"testing"
)

func TestDescribe(t *testing.T) {
	cases := []struct {
		name               string
		version, commit    string
		settings           map[string]string
		enabled            bool
		wantCommit, wantFM string
		wantMode           string
	}{
		{
			name: "stamped FIPS release", version: "v1.2.3", commit: "abc1234",
			settings:   map[string]string{"GOFIPS140": "v1.0.0-c2097c7c", "vcs.revision": "ignored"},
			enabled:    true,
			wantCommit: "abc1234", wantFM: "v1.0.0-c2097c7c", wantMode: "fips140 mode: enabled",
		},
		{
			name: "unstamped build falls back to the VCS revision", version: "dev",
			settings:   map[string]string{"vcs.revision": "def5678"},
			wantCommit: "def5678", wantFM: "none", wantMode: "fips140 mode: disabled",
		},
		{
			name: "nothing recorded", version: "dev",
			settings:   map[string]string{},
			wantCommit: "unknown", wantFM: "none", wantMode: "fips140 mode: disabled",
		},
		{
			name: "GOFIPS140=off reads as no module", version: "dev",
			settings:   map[string]string{"GOFIPS140": "off"},
			wantCommit: "unknown", wantFM: "none", wantMode: "fips140 mode: disabled",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			i := describe("sparcpull", c.version, c.commit, c.settings, c.enabled)
			if i.Commit != c.wantCommit || i.FIPSModule != c.wantFM || i.Go != runtime.Version() {
				t.Fatalf("got %+v", i)
			}
			s := i.String()
			for _, want := range []string{"sparcpull " + c.version + "\n", "commit: " + c.wantCommit + "\n",
				"fips140 module: " + c.wantFM + "\n", c.wantMode + "\n"} {
				if !strings.Contains(s, want) {
					t.Errorf("String() missing %q:\n%s", want, s)
				}
			}
		})
	}
}

// Read must report the process's real FIPS state, whatever the test binary
// was built with: CI's FIPS checks read this line.
func TestReadReportsTheRuntimeState(t *testing.T) {
	i := Read("x")
	if i.FIPSEnabled != fips140.Enabled() {
		t.Fatalf("FIPSEnabled = %v, crypto/fips140.Enabled() = %v", i.FIPSEnabled, fips140.Enabled())
	}
}
