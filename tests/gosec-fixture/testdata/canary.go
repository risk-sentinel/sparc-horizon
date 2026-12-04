// Package canary is a planted gosec defect. It is never built into Horizon:
// `go list ./...` skips testdata/, so the repository's own lint run, CodeQL's
// Go extraction and govulncheck never see it. ci.yml copies it into a
// throwaway module and requires gosec to report it.
package canary

import "os"

// Write is the plant: G306, a file written with permissions wider than 0600.
func Write(p string, b []byte) error {
	return os.WriteFile(p, b, 0o644)
}
