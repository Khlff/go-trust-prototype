package diff

import (
	"example.com/go-trust/internal/model"
	"sort"
	"strings"
)

func Compare(before, after model.Snapshot) []model.Change {
	paths := make(map[string]struct{})
	for p := range before.Modules {
		paths[p] = struct{}{}
	}
	for p := range after.Modules {
		paths[p] = struct{}{}
	}
	ordered := make([]string, 0, len(paths))
	for p := range paths {
		ordered = append(ordered, p)
	}
	sort.Strings(ordered)
	oldRequirements := requirements(before)
	newRequirements := requirements(after)
	changes := make([]model.Change, 0)
	for _, p := range ordered {
		b, bok := before.Modules[p]
		a, aok := after.Modules[p]
		switch {
		case !bok && aok:
			aCopy := a
			changes = append(changes, model.Change{Type: "added", Path: p, After: &aCopy})
		case bok && !aok:
			bCopy := b
			changes = append(changes, model.Change{Type: "removed", Path: p, Before: &bCopy})
		case bok && aok:
			bCopy, aCopy := b, a
			if b.Version != a.Version {
				changes = append(changes, model.Change{Type: "updated", Path: p, Before: &bCopy, After: &aCopy})
			}
			if replacement(b.Replace) != replacement(a.Replace) {
				changes = append(changes, model.Change{Type: "replacement_changed", Path: p, Before: &bCopy, After: &aCopy})
			}
			// A module's requirements can change even when its nominal version and
			// replacement path remain identical (notably with mutable local replaces).
			if b.Version == a.Version && replacement(b.Replace) == replacement(a.Replace) {
				old, current := oldRequirements[b.ID()], newRequirements[a.ID()]
				added, removed := difference(current, old), difference(old, current)
				if len(added)+len(removed) > 0 {
					changes = append(changes, model.Change{Type: "requirements_changed", Path: p,
						Before: &bCopy, After: &aCopy, AddedRequirements: added, RemovedRequirements: removed})
				}
			}
		}
	}
	return changes
}
func replacement(r *model.Replacement) string {
	if r == nil {
		return ""
	}
	return r.String()
}

// Index declarations by the full source ID so other versions stay separate.
func requirements(s model.Snapshot) map[string]map[string]struct{} {
	result := make(map[string]map[string]struct{})
	for _, edge := range s.Requirements {
		target, _, _ := strings.Cut(edge.To, "@")
		if target == "go" || target == "toolchain" {
			continue
		}
		if result[edge.From] == nil {
			result[edge.From] = make(map[string]struct{})
		}
		result[edge.From][edge.To] = struct{}{}
	}
	return result
}

func difference(a, b map[string]struct{}) []string {
	var result []string
	for id := range a {
		if _, exists := b[id]; !exists {
			result = append(result, id)
		}
	}
	sort.Strings(result)
	return result
}
