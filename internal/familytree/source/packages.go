package source

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// ErrNoPackages identifies a selection that matched no Go packages.
var ErrNoPackages = errors.New("source: no packages selected")

// Load obtains syntax and types for the selected build and its resolved imports.
// Empty Patterns selects ./... in Dir (or the current directory). Env overlays
// the process environment; explicit GOOS/GOARCH take precedence. The Go toolchain
// and build configuration must be trusted. Custom GOPACKAGESDRIVER programs are
// disabled: loading uses the installed Go tool, never a shell or go generate.
// Test variants are included only when requested; this assigns no test policy.
// A load/type error anywhere in the import graph returns no partial snapshot.
func Load(ctx context.Context, cfg Config) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, fmt.Errorf("load source: %w", err)
	}
	env := append(os.Environ(), cfg.Env...)
	if cfg.GOOS != "" {
		env = append(env, "GOOS="+cfg.GOOS)
	}
	if cfg.GOARCH != "" {
		env = append(env, "GOARCH="+cfg.GOARCH)
	}
	env = append(env, "GOPACKAGESDRIVER=off")
	patterns := cfg.Patterns
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	var flags []string
	if len(cfg.BuildTags) != 0 {
		flags = []string{"-tags=" + strings.Join(cfg.BuildTags, ",")}
	}
	roots, err := packages.Load(&packages.Config{
		Context: ctx, Dir: cfg.Dir, Env: env, Tests: cfg.Tests, BuildFlags: flags,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedDeps | packages.NeedTypes |
			packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedModule | packages.NeedForTest,
	}, patterns...)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return Snapshot{}, fmt.Errorf("load source: %w", ctxErr)
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("load source: %w", err)
	}
	if len(roots) == 0 {
		return Snapshot{}, fmt.Errorf("load source: %w", ErrNoPackages)
	}
	return packageSnapshot(ctx, roots)
}

func packageSnapshot(ctx context.Context, roots []*packages.Package) (Snapshot, error) {
	var loaded []*packages.Package
	packages.Visit(roots, func(pkg *packages.Package) bool {
		loaded = append(loaded, pkg)
		return true
	}, nil)
	slices.SortFunc(loaded, func(a, b *packages.Package) int { return strings.Compare(a.ID, b.ID) })
	// The Go test executable is tooling, not an application definition. Keep
	// internal/external test variants, but exclude only runners linked to an
	// actual ForTest variant by the trusted loader (not generated comments).
	testRunners := testRunnerIDs(loaded)
	var snapshot Snapshot
	var loadErrors []error
	for _, pkg := range loaded {
		if err := ctx.Err(); err != nil {
			return Snapshot{}, fmt.Errorf("load source: %w", err)
		}
		for _, err := range pkg.Errors {
			loadErrors = append(loadErrors, fmt.Errorf("package %s: %w", pkg.ID, err))
		}
		if testRunners[pkg.ID] && pkg.Name == "main" && pkg.ForTest == "" {
			continue
		}
		result := Package{ID: pkg.ID, ImportPath: pkg.PkgPath, Files: pkg.Syntax,
			FileSet: pkg.Fset, Info: pkg.TypesInfo, Types: pkg.Types}
		// go/packages parses CompiledGoFiles, which may live in separate build
		// cache directories. Keep the toolchain's original input provenance,
		// not adjusted //line positions or a guessed cache-path convention.
		if pkg.Fset != nil && len(pkg.GoFiles) != 0 {
			result.compilerOrigins = make(map[*ast.File][]string)
			for _, file := range pkg.Syntax {
				if file != nil && !slices.Contains(pkg.GoFiles, pkg.Fset.PositionFor(file.Pos(), false).Filename) {
					result.compilerOrigins[file] = slices.Clone(pkg.GoFiles)
				}
			}
		}
		if pkg.Module != nil {
			result.ModulePath = pkg.Module.Path
			result.downloadedModuleDir = downloadedModuleDirectory(pkg.Module)
		}
		if len(pkg.GoFiles) != 0 {
			result.Dir = filepath.Dir(pkg.GoFiles[0])
		}
		snapshot.Packages = append(snapshot.Packages, result)
	}
	if len(loadErrors) != 0 {
		return Snapshot{}, fmt.Errorf("load source: %w", errors.Join(loadErrors...))
	}
	return snapshot, nil
}

func testRunnerIDs(loaded []*packages.Package) map[string]bool {
	runners := make(map[string]bool)
	for _, pkg := range loaded {
		if pkg.ForTest != "" {
			runners[pkg.ForTest+".test"] = true
		}
	}
	return runners
}

func downloadedModuleDirectory(module *packages.Module) string {
	if module == nil || module.Main {
		return ""
	}
	if module.Replace != nil {
		module = module.Replace
	}
	// A filesystem replacement has no version. Remote-looking import paths
	// alone never establish dependency provenance.
	if module.Main || module.Version == "" {
		return ""
	}
	return module.Dir
}
