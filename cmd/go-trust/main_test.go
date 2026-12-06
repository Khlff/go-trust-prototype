package main

import (
	"path/filepath"
	"testing"
)

func TestCLIExitCodes(t *testing.T) {
	base := filepath.Join("..", "..", "fixtures", "scenarios")
	for _, tc := range []struct {
		name   string
		failOn string
		want   int
	}{
		{"01-без-изменений", "denied", 0},
		{"02-разрешённое-обновление", "denied", 0},
		{"04-неизвестный-модуль", "denied", 0},
		{"04-неизвестный-модуль", "unknown", 2},
		{"04-неизвестный-модуль", "none", 0},
		{"05-запрещённая-вложенная-зависимость", "denied", 2},
	} {
		folder := filepath.Join(base, tc.name)
		got := run([]string{"compare", "--before", filepath.Join(folder, "before"), "--after", filepath.Join(folder, "after"), "--policy", filepath.Join(folder, "policy.json"), "--format", "json", "--fail-on", tc.failOn})
		if got != tc.want {
			t.Errorf("%s fail-on=%s returned %d want %d", tc.name, tc.failOn, got, tc.want)
		}
	}
}

func TestUnexpectedArgumentBeforeFailOn(t *testing.T) {
	dir := filepath.Join("..", "..", "fixtures", "scenarios", "04-неизвестный-модуль")
	code := run([]string{"compare", "--before", filepath.Join(dir, "before"), "--after", filepath.Join(dir, "after"),
		"--policy", filepath.Join(dir, "policy.json"), "extra", "--fail-on", "unknown"})
	if code != 1 {
		t.Fatalf("got %d, want argument error (1)", code)
	}
}
