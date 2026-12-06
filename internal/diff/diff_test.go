package diff

import (
	"example.com/go-trust/internal/model"
	"testing"
)

func TestCompareUpdatedAndReplacement(t *testing.T) {
	before := model.Snapshot{MainPath: "example.test/app", Modules: map[string]model.Module{
		"example.test/app": {Path: "example.test/app", Main: true},
		"corp.test/auth":   {Path: "corp.test/auth", Version: "v1.0.0", Replace: &model.Replacement{Path: "../old"}},
	}}
	after := model.Snapshot{MainPath: "example.test/app", Modules: map[string]model.Module{
		"example.test/app": {Path: "example.test/app", Main: true},
		"corp.test/auth":   {Path: "corp.test/auth", Version: "v1.1.0", Replace: &model.Replacement{Path: "../new"}},
	}}
	changes := Compare(before, after)
	if len(changes) != 2 {
		t.Fatalf("got %#v", changes)
	}
	if changes[0].Type != "updated" || changes[1].Type != "replacement_changed" {
		t.Fatalf("got %#v", changes)
	}
}
func TestCompareRequirementGraphChangesWithoutVersionUpdate(t *testing.T) {
	mod := model.Module{Path: "corp.test/auth", Version: "v1.0.0"}
	base := model.Snapshot{MainPath: "example.test/app", Modules: map[string]model.Module{"example.test/app": {Path: "example.test/app", Main: true}, "corp.test/auth": mod}}
	base.Requirements = []model.Edge{{From: "corp.test/auth@v1.0.0", To: "corp.test/a@v1.0.0"}}
	newGraph := base
	newGraph.Requirements = []model.Edge{{From: "corp.test/auth@v1.0.0", To: "corp.test/b@v1.0.0"}}
	changes := Compare(base, newGraph)
	if len(changes) != 1 || changes[0].Type != "requirements_changed" {
		t.Fatalf("expected requirements_changed, got %+v", changes)
	}
}
