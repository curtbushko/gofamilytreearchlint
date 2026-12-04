package familytree

import (
	"errors"
	"fmt"
	"go/build"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

// ResourceID is a canonical repository-relative directory, using slash separators.
type ResourceID string

// PackageClass distinguishes governed, global, external and unclassified packages.
type PackageClass string

// Package classifications do not depend on import names or test variants.
const (
	GovernedPackage     PackageClass = "governed"
	GlobalPackage       PackageClass = "global"
	ExternalPackage     PackageClass = "external"
	UnclassifiedPackage PackageClass = "unclassified"
)

// Relation describes disk ancestry, not a complete dependency-rule verdict.
// In particular, global imports and FTA006 require package classification.
type Relation string

// Disk relations separate root endpoints from cross-root descendants.
const (
	Self        Relation = "self"
	Child       Relation = "child"
	Descendant  Relation = "descendant"
	Ancestor    Relation = "ancestor"
	CrossBranch Relation = "cross-branch"
	CrossRoot   Relation = "cross-root"
	RootToRoot  Relation = "root-to-root"
)

// Resource records a resource directory and its immediate parent. Global
// directories retain owners but do not receive governed-root privileges.
type Resource struct {
	ID, Parent ResourceID
	Dir        string
	Class      PackageClass
}

// SyntaxFile identifies a syntax file within a loaded package. Compiler cache
// filenames may be shared by distinct packages; Definition.PackageID and File
// supply this key without changing ordinary source/object identity.
type SyntaxFile struct {
	PackageID string
	Filename  string
}

// ResourceTree is a forest. Root is populated only for a single governed root;
// Roots is the authoritative, sorted list. Global owners are not governed roots.
// FileOwners keys are canonical absolute ordinary source filenames, including
// tests and handwritten generated files. SyntaxOwners is the authoritative map
// for package-qualified syntax, including compiler-synthesized files whose cache
// filenames are not unique. Those use validated original inputs from source.Load.
type ResourceTree struct {
	Root           ResourceID
	Roots          []ResourceID
	Resources      map[ResourceID]Resource
	FileOwners     map[string]ResourceID
	SyntaxOwners   map[SyntaxFile]ResourceID
	PackageClasses map[string]PackageClass
	PackageOwners  map[string]ResourceID
}

type ownershipLayout struct {
	repository string
	governed   []string
	global     string
	standard   string
}

func canonicalPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(absolute)
}

func within(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && !filepath.IsAbs(relative)
}

func resourceID(repository, dir string) ResourceID {
	relative, _ := filepath.Rel(repository, dir) // Both paths have already been validated.
	return ResourceID(filepath.ToSlash(relative))
}

func newOwnershipLayout(opts Options) (ownershipLayout, error) {
	root := opts.Root
	if root == "" {
		root = opts.Build.Dir
	}
	if root == "" {
		root = "."
	}
	repository, err := canonicalPath(root)
	if err != nil {
		return ownershipLayout{}, fmt.Errorf("repository: %w", err)
	}
	info, err := os.Stat(repository)
	if err != nil {
		return ownershipLayout{}, err
	}
	if !info.IsDir() {
		return ownershipLayout{}, fmt.Errorf("repository is not a directory: %s", repository)
	}
	layout := ownershipLayout{repository: repository}
	// A symlink named pkg does not move any definitions into global scope.
	global := filepath.Join(repository, "pkg")
	canonical, err := canonicalPath(global)
	if err == nil && canonical == global {
		layout.global = global
	} else if err != nil && !os.IsNotExist(err) {
		return ownershipLayout{}, fmt.Errorf("global directory: %w", err)
	}
	standard, err := canonicalPath(filepath.Join(build.Default.GOROOT, "src"))
	if err != nil {
		return ownershipLayout{}, fmt.Errorf("standard library: %w", err)
	}
	layout.standard = standard
	if err := layout.selectRoots(opts.Classification.GovernedRoots, opts.discovered); err != nil {
		return ownershipLayout{}, err
	}
	return layout, nil
}

func (l *ownershipLayout) selectRoots(roots []string, discovered bool) error {
	if len(roots) == 0 {
		roots = []string{"."}
	}
	for _, selection := range roots {
		path := selection
		if !filepath.IsAbs(path) {
			path = filepath.Join(l.repository, path)
		}
		dir, err := canonicalPath(path)
		if err != nil {
			return fmt.Errorf("governed root %q: %w", selection, err)
		}
		info, err := os.Stat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() || !within(l.repository, dir) || (l.global != "" && within(l.global, dir)) {
			return fmt.Errorf("invalid governed root %q", selection)
		}
		if err := l.validateOverlap(dir, discovered); err != nil {
			return err
		}
		l.governed = append(l.governed, dir)
	}
	slices.Sort(l.governed)
	return nil
}

func (l ownershipLayout) validateOverlap(dir string, discovered bool) error {
	for _, other := range l.governed {
		if !within(other, dir) && !within(dir, other) {
			continue
		}
		// Automatic discovery may carve command entry points out of a
		// module library or a command directly in cmd/. Each stays a separate
		// root; explicit arbitrary overlapping roots remain invalid.
		commandBoundary := (other == l.repository && conventionalCommand(l.repository, dir)) ||
			(dir == l.repository && conventionalCommand(l.repository, other)) ||
			(conventionalCommand(l.repository, other) && conventionalCommand(l.repository, dir) && other != dir)
		if !discovered || !commandBoundary {
			return fmt.Errorf("overlapping governed roots %q and %q", dir, other)
		}
	}
	return nil
}

func (l ownershipLayout) classify(dir string, pkg source.Package) (PackageClass, string) {
	if l.global != "" && within(l.global, dir) {
		return GlobalPackage, l.global
	}
	// Most-specific selected root wins for conventional command boundaries.
	for i := len(l.governed) - 1; i >= 0; i-- {
		root := l.governed[i]
		if within(root, dir) {
			return GovernedPackage, root
		}
	}
	// Local paths never become external through import spelling. Versioned
	// dependency provenance comes only from the trusted loader, and does not
	// authorize syntax escaping the resolved module directory through symlinks.
	if within(l.repository, dir) {
		return UnclassifiedPackage, ""
	}
	if within(l.standard, dir) {
		return ExternalPackage, ""
	}
	if moduleDir := pkg.DownloadedModuleDir(); moduleDir != "" {
		canonical, err := canonicalPath(moduleDir)
		if err == nil && within(canonical, dir) {
			return ExternalPackage, ""
		}
	}
	return UnclassifiedPackage, ""
}

func (t ResourceTree) addOwner(layout ownershipLayout, dir, root string, class PackageClass) ResourceID {
	owner := resourceID(layout.repository, dir)
	for {
		id := resourceID(layout.repository, dir)
		if _, exists := t.Resources[id]; exists {
			break
		}
		resource := Resource{ID: id, Dir: dir, Class: class}
		if dir != root {
			resource.Parent = resourceID(layout.repository, filepath.Dir(dir))
		}
		t.Resources[id] = resource
		if dir == root {
			break
		}
		dir = filepath.Dir(dir)
	}
	return owner
}

// buildResources assigns ownership from canonical disk paths, using trusted
// loader provenance for compiler-synthesized syntax. It returns no partial result
// on missing files, mixed-directory source origins or bad roots.
func buildResources(snapshot source.Snapshot, opts Options) (ResourceTree, error) {
	layout, err := newOwnershipLayout(opts)
	if err != nil {
		return ResourceTree{}, fmt.Errorf("build resources: %w", err)
	}
	tree := ResourceTree{Resources: make(map[ResourceID]Resource), FileOwners: make(map[string]ResourceID), SyntaxOwners: make(map[SyntaxFile]ResourceID), PackageClasses: make(map[string]PackageClass), PackageOwners: make(map[string]ResourceID)}
	for _, root := range layout.governed {
		id := tree.addOwner(layout, root, root, GovernedPackage)
		tree.Roots = append(tree.Roots, id)
	}
	if len(tree.Roots) == 1 {
		tree.Root = tree.Roots[0]
	}
	for _, pkg := range snapshot.Packages {
		if err := tree.addPackage(layout, pkg); err != nil {
			return ResourceTree{}, fmt.Errorf("build resources: package %q: %w", pkg.ID, err)
		}
	}
	return tree, nil
}

type syntaxDiskFile struct {
	path     string
	compiler bool
}

func packageDiskFiles(pkg source.Package) ([]syntaxDiskFile, string, error) {
	files := make([]syntaxDiskFile, 0, len(pkg.Files))
	dir := ""
	for _, file := range pkg.Files {
		if pkg.FileSet == nil || file == nil {
			return nil, "", errors.New("syntax without file position")
		}
		name := pkg.FileSet.PositionFor(file.Pos(), false).Filename
		if name == "" {
			return nil, "", errors.New("syntax without filename")
		}
		path, err := canonicalPath(name)
		if err != nil {
			return nil, "", fmt.Errorf("source file %q: %w", name, err)
		}
		origins := pkg.CompilerOrigins(file)
		files = append(files, syntaxDiskFile{path: path, compiler: len(origins) != 0})
		if len(origins) == 0 {
			origins = []string{path}
		}
		for _, origin := range origins {
			original, err := canonicalPath(origin)
			if err != nil {
				return nil, "", fmt.Errorf("source origin %q: %w", origin, err)
			}
			if dir != "" && dir != filepath.Dir(original) {
				return nil, "", errors.New("source files span canonical directories")
			}
			dir = filepath.Dir(original)
		}
	}
	if dir == "" && pkg.Dir != "" {
		canonical, err := canonicalPath(pkg.Dir)
		if err != nil {
			return nil, "", fmt.Errorf("directory: %w", err)
		}
		dir = canonical
	}
	return files, dir, nil
}

func (t ResourceTree) addPackage(layout ownershipLayout, pkg source.Package) error {
	files, dir, err := packageDiskFiles(pkg)
	if err != nil {
		return err
	}
	class, root := UnclassifiedPackage, ""
	if dir != "" {
		class, root = layout.classify(dir, pkg)
	}
	if previous, exists := t.PackageClasses[pkg.ID]; exists && previous != class {
		return errors.New("conflicting package identity")
	}
	t.PackageClasses[pkg.ID] = class
	if root == "" {
		return nil
	}
	owner := t.addOwner(layout, dir, root, class)
	if previous, exists := t.PackageOwners[pkg.ID]; exists && previous != owner {
		return errors.New("conflicting package owner")
	}
	t.PackageOwners[pkg.ID] = owner
	for _, file := range files {
		t.SyntaxOwners[SyntaxFile{PackageID: pkg.ID, Filename: file.path}] = owner
		if !file.compiler {
			t.FileOwners[file.path] = owner
		}
	}
	return nil
}

func lineage(tree ResourceTree, id ResourceID) ([]ResourceID, error) {
	var path []ResourceID
	seen := make(map[ResourceID]bool)
	for id != "" {
		node, ok := tree.Resources[id]
		if !ok || seen[id] {
			return nil, fmt.Errorf("invalid resource ancestry at %q", id)
		}
		seen[id] = true
		path = append(path, id)
		id = node.Parent
	}
	if len(path) == 0 {
		return nil, errors.New("empty resource identity")
	}
	return path, nil
}

// relation returns a path from caller to target, including both endpoints and
// their common ancestor once. Across roots it joins both root endpoints without
// inventing a repository parent (which would wrongly grant cross-root access).
func relation(tree ResourceTree, from, to ResourceID) (Relation, []ResourceID, error) {
	left, err := lineage(tree, from)
	if err != nil {
		return "", nil, fmt.Errorf("resource relation: %w", err)
	}
	right, err := lineage(tree, to)
	if err != nil {
		return "", nil, fmt.Errorf("resource relation: %w", err)
	}
	for i, a := range left {
		for j, b := range right {
			if a != b {
				continue
			}
			path := slices.Clone(left[:i+1])
			for k := j - 1; k >= 0; k-- {
				path = append(path, right[k])
			}
			return commonAncestorRelation(i, j), path, nil
		}
	}
	path := slices.Clone(left)
	for i := len(right) - 1; i >= 0; i-- {
		path = append(path, right[i])
	}
	if len(left) == 1 && len(right) == 1 && tree.Resources[from].Class == GovernedPackage && tree.Resources[to].Class == GovernedPackage {
		return RootToRoot, path, nil
	}
	return CrossRoot, path, nil
}

func commonAncestorRelation(fromDistance, toDistance int) Relation {
	switch {
	case fromDistance == 0 && toDistance == 0:
		return Self
	case fromDistance == 0 && toDistance == 1:
		return Child
	case fromDistance == 0:
		return Descendant
	case toDistance == 0:
		return Ancestor
	default:
		return CrossBranch
	}
}
