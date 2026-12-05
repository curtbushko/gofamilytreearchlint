package familytree

import (
	"testing"

	"github.com/curtbushko/gofamilytreearchlint/internal/familytree/source"
)

func constructedRoots(t *testing.T, graph Graph) {
	t.Helper()
	resources := make(map[ResourceID]Resource)
	for _, r := range graph.Resources {
		resources[r.ID] = r
	}
	for _, id := range []ResourceID{"cmd/dispatch", "cmd/report", constructedPlatform, constructedContracts} {
		r, ok := resources[id]
		if !ok || r.Parent != "" || r.Class != GovernedPackage {
			t.Fatalf("automatic root discovery lost %s: %+v", id, r)
		}
	}
	for child, parent := range map[ResourceID]ResourceID{constructedChild: constructedPlatform, constructedLeaf: constructedChild, constructedSibling: constructedPlatform, constructedMiddle: constructedContracts, constructedDeep: constructedMiddle} {
		if r, ok := resources[child]; !ok || r.Parent != parent {
			t.Fatalf("nested boundary %s -> %s lost: %+v", parent, child, r)
		}
	}
	if r := resources["pkg/message"]; r.Class != GlobalPackage {
		t.Fatalf("canonical pkg is not global: %+v", r)
	}
	// Both builds actually contain a legal governed-to-global call.
	found := false
	for _, edge := range graph.ResourceEdges {
		if edge.Source == constructedLeaf && edge.Target == "pkg/message" && edge.Kind == EdgeKind(source.Call) {
			found = true
		}
	}
	if !found {
		t.Fatal("global-use control was not exercised")
	}
}
