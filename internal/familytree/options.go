package familytree

import "github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"

// Options holds in-process analysis inputs, not an approved CLI contract.
type Options struct {
	Root           string
	Build          source.Config
	Classification ClassificationPolicy
}

// ClassificationPolicy selects governed directories relative to Root (the
// repository). Empty selects Root itself. This is an internal input, not a CLI
// contract. Global repository pkg scope and strict test/generated ownership are
// automatic; package names and entry points confer no privilege.
type ClassificationPolicy struct {
	GovernedRoots []string
}
