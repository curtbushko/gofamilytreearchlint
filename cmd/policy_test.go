package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const (
	lintOperation = "lint"
	malformedRule = "FTA009"
	forbiddenRule = "FTA011"
	skippedRule   = "FTA001"
	appFile       = "app/app.go"
	leafFile      = "app/child/leaf/leaf.go"
	withoutTests  = "--tests=false"
	childFile     = "app/child/child.go"
	appSource     = "package app\nfunc Run(){}\n"
)

type lintDiagnostic struct {
	Rule, Severity, Reason, Fix string
	Position                    struct {
		Filename     string
		Line, Column int
	}
}

func TestProcessSuppressionAndHardRules(t *testing.T) {
	binary := buildBinary(t)
	for _, tc := range []struct {
		name, directive string
		want            []string
		warning         bool
	}{
		{name: "warning", warning: true},
		{name: "valid", directive: "//familytree:ignore FTA007 -- intentionally distinct contracts"},
		{name: "unknown", directive: "//familytree:ignore FTA999 -- reason", want: []string{"FTA008"}, warning: true},
		{name: "short", directive: "//familytree:ignore FTA7 -- reason", want: []string{malformedRule}, warning: true},
		{name: "case", directive: "//familytree:ignore fta007 -- reason", want: []string{malformedRule}, warning: true},
		{name: "explanation", directive: "//familytree:ignore FTA007 --", want: []string{malformedRule}, warning: true},
		{name: "forbidden", directive: "//familytree:ignore FTA008 -- reason", want: []string{forbiddenRule}, warning: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := module(t, map[string]string{appFile: "package app\ntype Store interface {Save()}\n", childFile: "package child\n" + tc.directive + "\ntype Store interface {Load()}\n"})
			out, report, code := invoke(t, binary, dir, lintOperation, "--format=json")
			if (code != 0) != (len(tc.want) > 0) || report != "" {
				t.Fatalf("exit %d: %s %s", code, out, report)
			}
			var diagnostics []lintDiagnostic
			if err := json.Unmarshal([]byte(out), &diagnostics); err != nil {
				t.Fatal(err)
			}
			found := map[string]bool{}
			for _, d := range diagnostics {
				found[d.Rule] = true
				if d.Position.Line == 0 || d.Position.Column == 0 || d.Position.Filename == "" || d.Reason == "" || d.Fix == "" {
					t.Fatalf("not actionable: %+v", d)
				}
			}
			if found["FTA007"] != tc.warning {
				t.Fatalf("warning filtering: %s", out)
			}
			for _, id := range tc.want {
				if !found[id] {
					t.Fatalf("missing %s: %s", id, out)
				}
			}
		})
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{name: "hard-skipped", files: map[string]string{
			appFile:  "package app\nimport \"example.test/app/app/child/leaf\"\n//familytree:ignore FTA001 -- forbidden\nfunc Run(){leaf.Run()}\n",
			leafFile: "package leaf\nfunc Run(){}\n",
		}, want: []string{skippedRule, forbiddenRule}},
		{name: "unused", files: map[string]string{appFile: "package app\n//familytree:ignore FTA007 -- no duplicate\ntype Store interface {Save()}\n"}, want: []string{"FTA010"}},
		{name: "interface-and-upward", files: map[string]string{
			appFile:  "package app\ntype Store interface {Save()}\n",
			leafFile: "package leaf\nimport \"example.test/app/app\"\ntype DB struct{}\nfunc (DB) Save(){}\n//familytree:ignore FTA005 -- forbidden\nvar _ app.Store=DB{}\n",
		}, want: []string{"FTA002", "FTA004", "FTA005", forbiddenRule}},
		{name: "nested-pkg-is-not-global", files: map[string]string{
			appFile:                  appSource,
			"app/child/child.go":     "package child\nimport \"example.test/app/app/pkg/local\"\nfunc Run(){local.Run()}\n",
			"app/pkg/local/local.go": "package local\nfunc Run(){}\n",
		}, want: []string{"FTA003"}},
		{name: "tests-obey-sibling-boundaries", files: map[string]string{
			appFile:                appSource,
			"app/api/api.go":       "package api\n",
			"app/server/server.go": "package server\nfunc Run(){}\n",
			"app/api/api_test.go":  "package api\nimport \"example.test/app/app/server\"\nfunc Example(){server.Run()}\n",
		}, want: []string{"FTA003"}},
		{name: "global-to-governed", files: map[string]string{
			appFile:                appSource,
			"pkg/shared/shared.go": "package shared\nimport \"example.test/app/app\"\n//familytree:ignore FTA006 -- forbidden\nfunc Run(){app.Run()}\n",
		}, want: []string{"FTA006", forbiddenRule}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, report, code := invoke(t, binary, module(t, tc.files), lintOperation, "--format=json")
			if code == 0 || report != "" {
				t.Fatalf("false success: %d %s %s", code, out, report)
			}
			for _, id := range tc.want {
				if !strings.Contains(out, `"rule":"`+id+`"`) {
					t.Fatalf("missing hard/validation %s: %s", id, out)
				}
			}
		})
	}
}

func TestProcessBuildSelectionAndTests(t *testing.T) {
	binary := buildBinary(t)
	dir := module(t, map[string]string{
		appFile:                     appSource,
		"app/child/child.go":        "package child\nfunc Run(){}\n",
		leafFile:                    "package leaf\nfunc Run(){}\n",
		"app/alternate.go":          "//go:build alternate\n\npackage app\nimport \"example.test/app/app/child/leaf\"\nfunc Alternate(){leaf.Run()}\n",
		"app/child/generated.pb.go": "// Code generated by test. DO NOT EDIT.\n//go:build generated\n\npackage child\nimport \"example.test/app/app\"\nfunc Generated(){app.Run()}\n",
		"app/child/child_test.go":   "package child\nimport \"example.test/app/app/child/leaf\"\nfunc Example(){leaf.Run()}\n",
		"app/testonly_test.go":      "package app\nimport \"example.test/app/app/child/leaf\"\nfunc Example(){leaf.Run()}\n",
	})
	for _, tc := range []struct {
		args []string
		rule string
	}{
		{args: []string{lintOperation, withoutTests}},
		{args: []string{lintOperation}, rule: skippedRule},
		{args: []string{lintOperation, withoutTests, "--tags=alternate"}, rule: skippedRule},
		{args: []string{lintOperation, withoutTests, "--tags=generated"}, rule: "FTA002"},
	} {
		out, report, code := invoke(t, binary, dir, tc.args...)
		if (code != 0) != (tc.rule != "") || report != "" || (tc.rule != "" && !strings.Contains(out, tc.rule)) {
			t.Fatalf("%v: %d %s %s", tc.args, code, out, report)
		}
	}
}
