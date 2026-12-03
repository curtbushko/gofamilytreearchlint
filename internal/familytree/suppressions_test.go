package familytree

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

func TestSuppressionValidation(t *testing.T) {
	for _, tc := range []struct {
		text string
		rule RuleID
	}{
		{"FTA999 -- reason", ruleUnknown}, {"FTA7 -- reason", ruleMalformed},
		{"fta007 -- reason", ruleMalformed}, {"FTA００７ -- reason", ruleMalformed},
		{"FTA007", ruleMalformed}, {"FTA007 --  ", ruleMalformed},
		{"FTA007 extra -- reason", ruleMalformed}, {"FTA001 -- reason", ruleForbidden},
		{"FTA008 -- reason", ruleForbidden}, {"FTA011 -- reason", ruleForbidden},
		{"FTA999", ruleMalformed}, {"FTA007 -- reason", ruleUnused},
	} {
		t.Run(tc.text, func(t *testing.T) {
			snapshot := suppressionSnapshot(t, "package child\n//familytree:ignore "+tc.text+"\ntype Store interface{}\n")
			directives, diagnostics := parseDirectives(snapshot)
			diagnostics = append(diagnostics, applySuppressions(nil, directives)...)
			if len(diagnostics) != 1 || diagnostics[0].Rule != tc.rule || diagnostics[0].Severity != severityError || diagnostics[0].Position.Line != 2 || diagnostics[0].Position.Column != 1 || diagnostics[0].Reason == "" || diagnostics[0].Fix == "" {
				t.Fatalf("bad validation: %+v", diagnostics)
			}
		})
	}
}

func suppressionSnapshot(t *testing.T, text string) source.Snapshot {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "child.go", text, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return source.Snapshot{Packages: []source.Package{{FileSet: fs, Files: []*ast.File{file}}}}
}

func TestSuppressionDeclarationScope(t *testing.T) {
	for _, text := range []string{
		"package child\n//familytree:ignore FTA007 -- reason\ntype Store interface{}\ntype Other interface{}\n",
		"package child\ntype (\n//familytree:ignore FTA007 -- reason\nStore interface{}\nOther interface{}\n)\n",
		"package child\n//line fictitious.go:100\n//familytree:ignore FTA007 -- reason\ntype Store interface{}\ntype Other interface{}\n",
	} {
		snapshot := suppressionSnapshot(t, text)
		directives, validation := parseDirectives(snapshot)
		if len(validation) != 0 || len(directives) != 1 || !directives[0].Declaration.IsValid() {
			t.Fatalf("lost declaration: %+v %+v", directives, validation)
		}
		position := directives[0].Declaration
		other := position
		other.Line++
		foreign := position
		foreign.Filename = "other.go"
		input := make([]Diagnostic, 0, 14)
		input = append(input, Diagnostic{Rule: warningCode, Severity: severityWarning, Position: position}, Diagnostic{Rule: warningCode, Severity: severityWarning, Position: other}, Diagnostic{Rule: warningCode, Severity: severityWarning, Position: foreign})
		want := append([]Diagnostic(nil), input[1:]...)
		// Even an error carrying FTA007 must survive, along with every frozen hard/validation ID.
		for _, id := range []RuleID{"FTA001", "FTA002", "FTA003", "FTA004", "FTA005", "FTA006", "FTA007", ruleUnknown, ruleMalformed, ruleUnused, ruleForbidden} {
			diagnostic := Diagnostic{Rule: id, Severity: severityError, Position: position}
			input = append(input, diagnostic)
			want = append(want, diagnostic)
		}
		if got := applySuppressions(input, directives); !reflect.DeepEqual(got, want) {
			t.Fatalf("scope/hard error leak: %+v; want %+v", got, want)
		}
	}
}

func TestSuppressionCommentBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text string
		code RuleID
	}{
		{"package child\ntype Prior int //familytree:ignore FTA007 -- reason\ntype Store interface{}\n", ruleMalformed},
		{"package child\n//familytree:ignore FTA007 -- reason\nvar prior int\ntype Store interface{}\n", ruleUnused},
		{"package child\n//familytree:ignore FTA007 -- reason\nfunc f() { type Store interface{} }\n", ruleUnused},
		{"package child\n//familytree:ignore FTA007 -- reason\ntype (\nStore interface{}\nOther interface{}\n)\n", ruleUnused},
		{"package child\n//familytree:ignoreXYZ FTA007 -- reason\ntype Store interface{}\n", ruleMalformed},
	} {
		snapshot := suppressionSnapshot(t, tc.text)
		// Repeated representations must not double either validation or unused errors.
		snapshot.Packages = append(snapshot.Packages, snapshot.Packages[0])
		directives, diagnostics := parseDirectives(snapshot)
		diagnostics = append(diagnostics, applySuppressions(nil, directives)...)
		if len(diagnostics) != 1 || diagnostics[0].Rule != tc.code {
			t.Fatalf("bad boundary: %+v", diagnostics)
		}
	}
	for _, text := range []string{"package child\n/*familytree:ignore FTA007 -- reason*/\ntype Store interface{}\n", "package child\n// prose familytree:ignore FTA007 -- reason\ntype Store interface{}\n"} {
		directives, validation := parseDirectives(suppressionSnapshot(t, text))
		if len(directives) != 0 || len(validation) != 0 {
			t.Fatalf("ordinary comment treated as directive: %+v %+v", directives, validation)
		}
	}
}

func TestSuppressionRealDeclarationLocality(t *testing.T) {
	root := t.TempDir()
	writeOwnershipFiles(t, root, map[string]string{
		cgoModuleFile:      duplicateNameModule,
		duplicateAppFile:   "package app\ntype Store interface { Save() }\ntype Other interface { Run() }\n",
		duplicateChildFile: "package child\n//familytree:ignore FTA007 -- Store is separate\ntype Store interface { Read() }\ntype Other interface { Close() }\n",
	})
	analysis := dependencyAnalysis(t, root, nil, false, nil)
	warnings, err := (DuplicateNameRule{}).Check(t.Context(), analysis)
	if err != nil || len(warnings) != 2 {
		t.Fatalf("want two real warnings: %+v %v", warnings, err)
	}
	directives, validation := parseDirectives(analysis.Source)
	filtered := applySuppressions(warnings, directives)
	if len(validation) != 0 || len(filtered) != 1 || filtered[0].Rule != warningCode || filtered[0].Position.Line != 4 {
		t.Fatalf("declaration scope leaked: %+v %+v", filtered, validation)
	}
}

// GO-CODE-001 / ARCH-01: adjacency must select one declaration, not a line.
func TestSuppressionRealFollowingDeclaration(t *testing.T) {
	for _, tc := range []struct {
		name, body, keep string
		warnings         int
		unused           bool
	}{
		{"function body", "func f() { type Store interface { Read() } }", duplicateStore, 1, true},
		{"later declaration", "type Store interface { Read() }; type Other interface { Close() }", "Other", 2, false},
		{"unwarned first declaration", "type Unrelated int; type Store interface { Read() }", duplicateStore, 1, true},
		{"group direct names", "type (Store interface { Read() }; Other interface { Close() })", "", 2, false},
		{"spec only", "type (\n//familytree:ignore FTA007 -- spec only\nStore interface { Read() }; Other interface { Close() }\n)", "Other", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			child := "package child\n//familytree:ignore FTA007 -- declaration only\n" + tc.body + "\n"
			if tc.name == "spec only" {
				child = "package child\n" + tc.body + "\n"
			}
			writeOwnershipFiles(t, root, map[string]string{
				cgoModuleFile:      duplicateNameModule,
				duplicateAppFile:   "package app\ntype Store interface { Save() }\ntype Other interface { Run() }\n",
				duplicateChildFile: child,
			})
			analysis := dependencyAnalysis(t, root, nil, false, nil)
			warnings, err := (DuplicateNameRule{}).Check(t.Context(), analysis)
			if err != nil || len(warnings) != tc.warnings {
				t.Fatalf("want %d real warnings: %+v %v", tc.warnings, warnings, err)
			}
			directives, validation := parseDirectives(analysis.Source)
			if len(validation) != 0 || len(directives) != 1 {
				t.Fatalf("want one valid directive: %+v %+v", directives, validation)
			}
			var want []Diagnostic
			if tc.keep != "" {
				offset := strings.LastIndex(child, tc.keep+" interface")
				for _, warning := range warnings {
					if warning.Position.Offset == offset {
						want = append(want, warning)
					}
				}
				if len(want) != 1 {
					t.Fatalf("missing baseline warning for %s: %+v", tc.keep, warnings)
				}
			}
			if tc.unused {
				want = append(want, directiveDiagnostic(ruleUnused, directives[0]))
			}
			if got := applySuppressions(warnings, directives); !reflect.DeepEqual(got, want) {
				t.Fatalf("declaration locality: got %+v; want %+v", got, want)
			}
		})
	}
}

func TestSuppressionRealWarnings(t *testing.T) {
	for _, tc := range []struct {
		name, comment string
		warnings      int
		validation    RuleID
	}{
		{"explained", "//familytree:ignore FTA007 -- intentionally separate\n", 0, ""},
		{"missing reason", "//familytree:ignore FTA007\n", 1, ruleMalformed},
		{"unknown", "//familytree:ignore FTA999 -- reason\n", 1, ruleUnknown},
		{"hard rule", "//familytree:ignore FTA001 -- reason\n", 1, ruleForbidden},
		{"blank gap", "//familytree:ignore FTA007 -- reason\n\n", 1, ruleUnused},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeOwnershipFiles(t, root, map[string]string{cgoModuleFile: duplicateNameModule, duplicateAppFile: duplicateAppSource, duplicateChildFile: "package child\n" + tc.comment + "type Store interface { Read() }\ntype Other interface{}\n", "app/child/helpers_test.go": "package child\nfunc helper() {}\n"})
			analysis := dependencyAnalysis(t, root, nil, true, nil)
			warnings, err := (DuplicateNameRule{}).Check(t.Context(), analysis)
			if err != nil || len(warnings) != 1 {
				t.Fatalf("missing real warning: %+v %v", warnings, err)
			}
			directives, validation := parseDirectives(analysis.Source)
			filtered := append(applySuppressions(warnings, directives), validation...)
			counts := map[RuleID]int{}
			for _, d := range filtered {
				counts[d.Rule]++
			}
			expectedCount := tc.warnings
			if tc.validation != "" {
				expectedCount++
			}
			if counts[warningCode] != tc.warnings || (tc.validation != "" && counts[tc.validation] != 1) || len(filtered) != expectedCount {
				t.Fatalf("unexpected filtering: %+v", filtered)
			}
			if tc.validation == "" && (len(directives) != 1 || directives[0].Reason != "intentionally separate") {
				t.Fatalf("lost/doubled directive: %+v", directives)
			}
			againDirectives, againValidation := parseDirectives(analysis.Source)
			again := append(applySuppressions(warnings, againDirectives), againValidation...)
			if !reflect.DeepEqual(again, filtered) {
				t.Fatalf("unstable filtering: %+v; want %+v", again, filtered)
			}
		})
	}
}
