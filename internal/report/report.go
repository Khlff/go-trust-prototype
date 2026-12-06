package report

import (
	"bufio"
	"encoding/json"
	"example.com/go-trust/internal/model"
	"fmt"
	"io"
	"strings"
)

func Write(w io.Writer, r model.Report, format string) error {
	if format == "json" {
		e := json.NewEncoder(w)
		e.SetIndent("", "  ")
		return e.Encode(r)
	}
	if format != "text" {
		return fmt.Errorf("unknown output format %q", format)
	}
	out := bufio.NewWriter(w)
	fmt.Fprintln(out, "GO-TRUST | сравнение зависимостей")
	fmt.Fprintf(out, "Добавлено: %d | удалено: %d | обновлено: %d | изменено replace: %d | модулей с изменёнными требованиями: %d\n", r.Summary.Added, r.Summary.Removed, r.Summary.Updated, r.Summary.ReplacementChanges, r.Summary.RequirementChanges)
	for _, c := range r.Changes {
		switch c.Type {
		case "added":
			fmt.Fprintf(out, "  + модуль %s\n", c.After.ID())
		case "removed":
			fmt.Fprintf(out, "  − модуль %s\n", c.Before.ID())
		case "updated":
			fmt.Fprintf(out, "  Версия %s: %s → %s\n", c.Path, c.Before.Version, c.After.Version)
		case "replacement_changed":
			fmt.Fprintf(out, "  replace %s: %s → %s\n", c.Path, replacementLabel(c.Before.Replace), replacementLabel(c.After.Replace))
		case "requirements_changed":
			for _, id := range c.RemovedRequirements {
				fmt.Fprintf(out, "  − требование %s → %s\n", c.Path, id)
			}
			for _, id := range c.AddedRequirements {
				fmt.Fprintf(out, "  + требование %s → %s\n", c.Path, id)
			}
		}
	}
	fmt.Fprintf(out, "Решения: DENIED=%d UNKNOWN=%d ALLOWED=%d\n", r.Summary.Denied, r.Summary.Unknown, r.Summary.Allowed)
	for _, f := range r.Findings {
		fmt.Fprintf(out, "\n[%s] %s (%s)\n  %s\n", f.Status, (model.Module{Path: f.Module, Version: f.Version}).ID(), f.Rule, f.Details)
		if len(f.Chain) > 0 {
			fmt.Fprintf(out, "  Цепочка требований: %s\n", strings.Join(f.Chain, " -> "))
		} else {
			fmt.Fprintln(out, "  Цепочка требований: не установлена")
		}
	}
	if len(r.Findings) == 0 {
		fmt.Fprintln(out, "Изменений, требующих проверки, не обнаружено.")
	}
	return out.Flush()
}

func replacementLabel(r *model.Replacement) string {
	if r == nil {
		return "нет"
	}
	return r.String()
}
