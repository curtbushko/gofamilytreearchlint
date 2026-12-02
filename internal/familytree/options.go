package familytree

import "github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"

// Options holds in-process analysis inputs, not an approved CLI contract.
type Options struct {
	Root           string
	Build          source.Config
	Classification ClassificationPolicy
}

// ClassificationPolicy is an unresolved-policy seam. No path-based trust,
// allowlist syntax, entry-point privilege or test-scope default is selected here.
type ClassificationPolicy struct {
	IndependentPackageIDs []string
	EntryPackageIDs       []string
	TestScope             string
}
