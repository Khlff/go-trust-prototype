package analyzer

import (
	"fmt"
	"sort"
	"strings"

	"example.com/go-trust/internal/diff"
	"example.com/go-trust/internal/model"
	"example.com/go-trust/internal/policy"
)

func Analyze(before, after model.Snapshot, p policy.Policy) model.Report {
	changes := diff.Compare(before, after)
	out := model.Report{Before: before.Project, After: after.Project, Changes: changes, Findings: []model.Finding{}}
	for _, c := range changes {
		switch c.Type {
		case "added":
			out.Summary.Added++
		case "removed":
			out.Summary.Removed++
		case "updated":
			out.Summary.Updated++
		case "replacement_changed":
			out.Summary.ReplacementChanges++
		case "requirements_changed":
			out.Summary.RequirementChanges++
		}
		if c.After == nil {
			continue
		}
		// Root edits are expected when updating direct dependencies. Record them
		// as evidence, and issue a finding only under the explicit prohibition.
		if c.After.Main {
			if !p.DenyChangedRequirements {
				continue
			}
			out.Findings = append(out.Findings, model.Finding{
				Rule: "changed-requirements", Status: "DENIED", Module: c.Path,
				Details: "Политика запрещает изменение требований корневого модуля", Chain: []string{c.Path},
			})
			out.Summary.Denied++
			continue
		}
		// Evaluate the new effective module once, even when version and replacement both changed.
		if c.Type == "replacement_changed" && hasVersionChange(changes, c.Path) {
			continue
		}
		m := *c.After
		status, rule, details := evaluate(m, c, p)
		chain := FindChain(after, m.Path)
		out.Findings = append(out.Findings, model.Finding{Status: status, Rule: rule, Module: m.Path, Version: m.Version, Details: details, Chain: chain})
		switch status {
		case "DENIED":
			out.Summary.Denied++
		case "UNKNOWN":
			out.Summary.Unknown++
		case "ALLOWED":
			out.Summary.Allowed++
		}
	}
	sort.Slice(out.Findings, func(i, j int) bool {
		severity := map[string]int{"DENIED": 0, "UNKNOWN": 1, "ALLOWED": 2}
		if severity[out.Findings[i].Status] != severity[out.Findings[j].Status] {
			return severity[out.Findings[i].Status] < severity[out.Findings[j].Status]
		}
		return out.Findings[i].Module < out.Findings[j].Module
	})
	return out
}
func hasVersionChange(changes []model.Change, path string) bool {
	for _, c := range changes {
		if c.Path == path && (c.Type == "updated" || c.Type == "added") {
			return true
		}
	}
	return false
}
func evaluate(m model.Module, c model.Change, p policy.Policy) (string, string, string) {
	if policy.Any(p.DeniedModules, m.Path) {
		return "DENIED", "denied-module", "Путь модуля запрещён политикой"
	}
	if m.Replace != nil && m.Replace.Version != "" && policy.Any(p.DeniedModules, m.Replace.Path) {
		return "DENIED", "denied-replacement-target", "Целевой модуль replace запрещён политикой"
	}
	if ok, exists := policy.ApprovedVersion(p, m.Path, m.Version); exists && !ok {
		return "DENIED", "unapproved-version", fmt.Sprintf("Версия %s отсутствует в списке разрешённых", m.Version)
	}
	if m.Replace != nil && m.Replace.Version == "" && !p.AllowLocalReplacements {
		return "DENIED", "local-replacement", "Локальные replace запрещены политикой"
	}
	if p.DenyChangedReplacements && c.Before != nil && replacement(c.Before.Replace) != replacement(c.After.Replace) {
		return "DENIED", "changed-replacement", "Изменился целевой модуль или каталог replace"
	}
	if c.Type == "requirements_changed" {
		if p.DenyChangedRequirements {
			return "DENIED", "changed-requirements", "Изменился набор объявленных требований при неизменной версии модуля и пути replace"
		}
		return "UNKNOWN", "changed-requirements", "Изменился набор требований без смены версии или пути replace: требуется проверка"
	}
	if !policy.Any(p.AllowedModules, m.Path) {
		return "UNKNOWN", "unapproved-module", "Модуль не включён в список разрешённых и не запрещён явно"
	}
	return "ALLOWED", "trusted-module", "Модуль соответствует проверенным правилам политики"
}
func replacement(r *model.Replacement) string {
	if r == nil {
		return ""
	}
	return r.String()
}

// FindChain finds a shortest root-to-module chain in the selected-version projection
// of the Go requirement graph. It explains declared requirements, not import reachability.
func FindChain(s model.Snapshot, target string) []string {
	if target == s.MainPath {
		return []string{target}
	}
	adj := map[string]map[string]bool{}
	for _, edge := range s.Requirements {
		from, fromVersion, ok1 := splitID(edge.From)
		if edge.From == s.MainPath {
			from, fromVersion, ok1 = s.MainPath, "", true
		}
		to, _, ok2 := splitID(edge.To)
		if !ok1 || !ok2 || to == "go" || to == "toolchain" {
			continue
		}
		selected, exists := s.Modules[from]
		if !exists || !(selected.Main || selected.Version == fromVersion) {
			continue
		}
		if _, exists := s.Modules[to]; !exists {
			continue
		}
		if adj[from] == nil {
			adj[from] = map[string]bool{}
		}
		adj[from][to] = true
	}
	queue := []string{s.MainPath}
	parent := map[string]string{s.MainPath: ""}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		neighbors := make([]string, 0, len(adj[current]))
		for x := range adj[current] {
			neighbors = append(neighbors, x)
		}
		sort.Strings(neighbors)
		for _, x := range neighbors {
			if _, visited := parent[x]; visited {
				continue
			}
			parent[x] = current
			if x == target {
				chain := []string{target}
				for v := target; v != s.MainPath; {
					v = parent[v]
					chain = append(chain, v)
				}
				for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
					chain[i], chain[j] = chain[j], chain[i]
				}
				return chain
			}
			queue = append(queue, x)
		}
	}
	return nil
}
func splitID(s string) (string, string, bool) {
	n := strings.LastIndex(s, "@")
	if n <= 0 {
		return "", "", false
	}
	return s[:n], s[n+1:], true
}
