package familytree

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// discoverLayout uses selected package locations, never observed import/call
// edges, to recognize conventional layout boundaries. internal is a visibility
// container; its immediate resources are independent roots when no module-root
// library exists. A library owns its descendants except conventional commands.
func discoverLayout(snapshot source.Snapshot, opts Options) (Options, error) {
	layout, err := newOwnershipLayout(opts)
	if err != nil {
		return Options{}, err
	}
	roots := make(map[string]bool)
	library := false
	for _, pkg := range snapshot.Packages {
		_, dir, err := packageDiskFiles(pkg)
		if err != nil {
			return Options{}, err
		}
		if dir == layout.repository {
			library = true
		}
	}
	for _, pkg := range snapshot.Packages {
		_, dir, err := packageDiskFiles(pkg)
		if err != nil {
			return Options{}, err
		}
		if dir == "" || !within(layout.repository, dir) {
			continue
		}
		relative, err := filepath.Rel(layout.repository, dir)
		if err != nil {
			return Options{}, fmt.Errorf("package directory: %w", err)
		}
		if root := conventionalRoot(pkg, relative, library); root != "" {
			roots[root] = true
		}
	}
	if library || len(roots) == 0 {
		roots["."] = true
	}
	for root := range roots {
		opts.Classification.GovernedRoots = append(opts.Classification.GovernedRoots, root)
	}
	slices.Sort(opts.Classification.GovernedRoots)
	opts.discovered = true
	return opts, nil
}

func conventionalRoot(pkg source.Package, relative string, library bool) string {
	parts := strings.Split(filepath.ToSlash(relative), "/")
	switch parts[0] {
	case "pkg":
		return ""
	case "cmd":
		// Only selected actual command packages establish entry-point roots.
		if pkg.Types != nil && pkg.Types.Name() == "main" && len(parts) <= 2 {
			return relative
		}
		return ""
	default:
		if library {
			return ""
		}
		if parts[0] == "internal" && len(parts) > 1 {
			return filepath.Join(parts[:2]...)
		}
		return parts[0]
	}
}

func conventionalCommand(repository, dir string) bool {
	relative, err := filepath.Rel(repository, dir)
	if err != nil {
		return false
	}
	parts := strings.Split(filepath.ToSlash(relative), "/")
	return parts[0] == "cmd" && len(parts) <= 2
}
