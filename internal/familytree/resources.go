package familytree

import (
	"fmt"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// ResourceID identifies a disk-owned resource.
type ResourceID string

// PackageClass distinguishes governed, independent, external and unclassified packages.
type PackageClass string

// Relation describes self, child, descendant, ancestor or cross-branch ownership.
type Relation string

// Resource records a resource directory and its immediate parent.
type Resource struct {
	ID, Parent ResourceID
	Dir        string
}

// ResourceTree holds ownership and classification without inferring trust from names.
type ResourceTree struct {
	Root           ResourceID
	Resources      map[ResourceID]Resource
	FileOwners     map[string]ResourceID
	PackageClasses map[string]PackageClass
}

// buildResources returns no partial ownership while classification is unimplemented.
//
//nolint:unparam // The contracted zero result must accompany the skeleton error.
func buildResources(_ source.Snapshot, _ Options) (ResourceTree, error) {
	return ResourceTree{}, fmt.Errorf("build resources: %w", ErrNotImplemented)
}

// relation cannot fabricate a path while ownership is unimplemented.
//
//nolint:unparam // The contracted empty path must accompany the skeleton error.
func relation(_ ResourceTree, _, _ ResourceID) (Relation, []ResourceID, error) {
	return "", nil, fmt.Errorf("resource relation: %w", ErrNotImplemented)
}
