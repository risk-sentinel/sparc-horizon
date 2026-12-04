// Package version reports what a Horizon binary is: its release, the commit it
// was built from, the Go toolchain, the FIPS 140-3 module it was built with,
// and whether FIPS mode is on at run time (#165).
//
// The build metadata (`go version -m`) says which module was linked in. Only
// the running binary can say the module is active, so -version reports both:
// an operator verifying a downloaded binary checks the runtime line, not the
// build line.
//
// NIST: SC-13 — cryptography is Go's FIPS 140-3 module, built in with
// GOFIPS140 (the Dockerfile's ARG is the one pin) and enabled by default in
// the binary (fips140=on). fips140=only is not used: RFC 9562 defines UUIDv5
// over SHA-1, which Horizon's deterministic identifiers depend on, and SHA-1
// there derives a name, it protects nothing.
// NIST: SR-4 — the release and commit are stamped at build time, so a binary
// names the source it came from.
package version

import (
	"crypto/fips140"
	"fmt"
	"runtime"
	"runtime/debug"
)

// Version and Commit are stamped at build time with
// -ldflags "-X github.com/risk-sentinel/sparc-horizon/internal/version.Version=v1.2.3".
// Unstamped builds (go run, go test) report "dev" and the VCS revision Go
// recorded, if any.
var (
	Version = "dev"
	Commit  = ""
)

// Info is one binary's identity.
type Info struct {
	Name        string
	Version     string
	Commit      string
	Go          string
	FIPSModule  string // GOFIPS140 as built, e.g. v1.0.0-c2097c7c; "none" when absent
	FIPSEnabled bool   // crypto/fips140.Enabled() in this process
}

// Read describes the running binary.
func Read(name string) Info {
	return describe(name, Version, Commit, settings(), fips140.Enabled())
}

// describe is Read with its inputs passed in, so the formatting and fallbacks
// are testable without building a FIPS binary.
func describe(name, version, commit string, s map[string]string, enabled bool) Info {
	i := Info{
		Name:        name,
		Version:     version,
		Commit:      commit,
		Go:          runtime.Version(),
		FIPSModule:  s["GOFIPS140"],
		FIPSEnabled: enabled,
	}
	if i.Commit == "" {
		i.Commit = s["vcs.revision"]
	}
	if i.Commit == "" {
		i.Commit = "unknown"
	}
	if i.FIPSModule == "" || i.FIPSModule == "off" {
		i.FIPSModule = "none"
	}
	return i
}

func settings() map[string]string {
	m := map[string]string{}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			m[s.Key] = s.Value
		}
	}
	return m
}

// String is what -version prints. The last line is the one to check.
func (i Info) String() string {
	state := "disabled"
	if i.FIPSEnabled {
		state = "enabled"
	}
	return fmt.Sprintf("%s %s\ncommit: %s\ngo: %s\nfips140 module: %s\nfips140 mode: %s\n",
		i.Name, i.Version, i.Commit, i.Go, i.FIPSModule, state)
}
