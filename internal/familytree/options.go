package familytree

import "github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"

// Options holds in-process analysis inputs; the command discovers its repository
// from the current directory.
type Options struct {
	Root           string
	Build          source.Config
	Classification ClassificationPolicy
	// discovered enables only conventional command boundaries inside a module-root library.
	discovered bool
}

// ClassificationPolicy selects governed directories relative to Root (the
// repository). Analyze discovers conventional roots when this is empty; the
// lower-level ownership builder alone defaults to Root. Explicit roots cannot
// overlap. Global pkg scope and strict test/generated ownership are automatic;
// command roots receive no descendant or blanket entry-point exemption.
type ClassificationPolicy struct {
	GovernedRoots []string
}
