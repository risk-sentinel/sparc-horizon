package view

import (
	"errors"
	"fmt"
	"strings"

	"github.com/risk-sentinel/sparc-horizon/internal/tree"
)

// RoleAliases collects repeated -role-alias doc-role=contract-role flags
// into Options.RoleAliases. It is a flag.Value, shared by mockserver and
// treereport so the two read a folder the same way (#149).
type RoleAliases map[string]tree.Role

func (a RoleAliases) String() string { return fmt.Sprint(map[string]tree.Role(a)) }

// Set adds one alias. The target must be a role the contract enumerates.
func (a RoleAliases) Set(s string) error {
	from, to, ok := strings.Cut(s, "=")
	role := tree.Role(to)
	if !ok || from == "" || (role != tree.AuthorizingOfficial && role != tree.SystemOwner && role != tree.ISSO) {
		return errors.New("want <document role-id>=<authorizing-official|system-owner|information-system-security-officer>")
	}
	a[from] = role
	return nil
}
