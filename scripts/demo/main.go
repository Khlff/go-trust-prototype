// Command demo runs the seven practice scenarios against the compiled CLI.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"example.com/go-trust/internal/model"
	"example.com/go-trust/internal/report"
)

type scenario struct {
	name     string
	expected model.Summary
}

var scenarios = []scenario{
	{"01-без-изменений", model.Summary{}},
	{"02-разрешённое-обновление", model.Summary{Updated: 1, ReplacementChanges: 1, RequirementChanges: 1, Allowed: 1}},
	{"03-неодобренная-версия", model.Summary{Updated: 1, ReplacementChanges: 1, RequirementChanges: 1, Denied: 1}},
	{"04-неизвестный-модуль", model.Summary{Added: 1, Updated: 1, ReplacementChanges: 1, RequirementChanges: 1, Allowed: 1, Unknown: 1}},
	{"05-запрещённая-вложенная-зависимость", model.Summary{Added: 1, Updated: 1, ReplacementChanges: 1, RequirementChanges: 1, Allowed: 1, Denied: 1}},
	{"06-смена-каталога-замены", model.Summary{Removed: 1, ReplacementChanges: 1, Denied: 1}},
	{"07-изменение-требований", model.Summary{RequirementChanges: 1, Denied: 1}},
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Укажите путь к исполняемому файлу go-trust.")
		os.Exit(1)
	}
	passed, technical := 0, 0
	changes, allowed, denied, unknown := 0, 0, 0, 0
	for _, s := range scenarios {
		fmt.Printf("\n=== %s ===\n", s.name)
		r, code, err := compare(os.Args[1], s.name)
		if err != nil {
			technical++
			fmt.Printf("Результат: ОШИБКА выполнения (%v)\n", err)
			continue
		}
		if err := report.Write(os.Stdout, r, "text"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		changes += len(r.Changes)
		allowed += r.Summary.Allowed
		denied += r.Summary.Denied
		unknown += r.Summary.Unknown
		wantCode := 0
		if s.expected.Denied > 0 {
			wantCode = 2
		}
		fmt.Printf("Код CLI: %d (ожидался %d)\n", code, wantCode)
		if code == wantCode && r.Summary == s.expected {
			passed++
			fmt.Println("Результат: ПРОЙДЕН")
		} else {
			fmt.Printf("Результат: РАСХОЖДЕНИЕ. Ожидаемая сводка: %+v\n", s.expected)
		}
	}
	fmt.Printf("\n=== Итог прогона ===\nСценариев: %d | пройдено: %d | расхождений: %d | технических ошибок: %d\n",
		len(scenarios), passed, len(scenarios)-passed-technical, technical)
	fmt.Printf("По полученным отчётам: изменений %d | ALLOWED=%d DENIED=%d UNKNOWN=%d\n", changes, allowed, denied, unknown)
	if passed != len(scenarios) {
		fmt.Println("Итог: ПРОГОН НЕ ПРОЙДЕН")
		os.Exit(1)
	}
	fmt.Println("Итог: ВСЕ СЦЕНАРИИ ПРОЙДЕНЫ")
}

func compare(bin, name string) (model.Report, int, error) {
	dir := filepath.Join("fixtures", "scenarios", name)
	cmd := exec.Command(bin, "compare", "--before", filepath.Join(dir, "before"), "--after", filepath.Join(dir, "after"),
		"--policy", filepath.Join(dir, "policy.json"), "--format", "json", "--fail-on", "denied")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	code := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 2 {
			return model.Report{}, 0, err
		}
		code = 2
	}
	var r model.Report
	err = json.Unmarshal(data, &r)
	if err == nil && (r.Changes == nil || r.Findings == nil || r.After == "") {
		err = errors.New("неполный JSON-отчёт CLI")
	}
	return r, code, err
}
