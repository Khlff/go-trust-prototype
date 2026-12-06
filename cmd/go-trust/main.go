package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"example.com/go-trust/internal/analyzer"
	"example.com/go-trust/internal/collector"
	"example.com/go-trust/internal/policy"
	"example.com/go-trust/internal/report"
)

func main() { os.Exit(run(os.Args[1:])) }
func run(args []string) int {
	if len(args) < 1 || args[0] != "compare" {
		usage()
		return 1
	}
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	before := fs.String("before", "", "каталог исходного проекта")
	after := fs.String("after", "", "каталог изменённого проекта")
	policyFile := fs.String("policy", "", "путь к JSON-файлу политики")
	format := fs.String("format", "text", "text или json")
	allowNetwork := fs.Bool("allow-network", false, "разрешить Go загружать модули через сеть (по умолчанию запрещено)")
	failOn := fs.String("fail-on", "denied", "denied, unknown или none")

	if err := fs.Parse(args[1:]); err != nil {
		return 1
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "неожиданный аргумент %q\n", fs.Arg(0))
		return 1
	}
	if *before == "" || *after == "" || *policyFile == "" {
		fmt.Fprintln(os.Stderr, "обязательны --before, --after и --policy")
		return 1
	}
	if *failOn != "denied" && *failOn != "unknown" && *failOn != "none" {
		fmt.Fprintln(os.Stderr, "--fail-on: denied, unknown или none")
		return 1
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintln(os.Stderr, "--format: text или json")
		return 1
	}

	p, err := policy.Load(*policyFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка политики:", err)
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	b, err := collector.Collect(ctx, *before, *allowNetwork)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка исходного проекта:", err)
		return 1
	}

	a, err := collector.Collect(ctx, *after, *allowNetwork)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка изменённого проекта:", err)
		return 1
	}

	if b.MainPath != a.MainPath {
		fmt.Fprintf(os.Stderr, "разные корневые модули: %s vs %s\n", b.MainPath, a.MainPath)
		return 1
	}

	r := analyzer.Analyze(b, a, p)
	if err := report.Write(os.Stdout, r, *format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if *failOn == "denied" && r.Summary.Denied > 0 {
		return 2
	}
	if *failOn == "unknown" && (r.Summary.Denied > 0 || r.Summary.Unknown > 0) {
		return 2
	}
	return 0
}

func usage() {
	fmt.Fprintln(os.Stderr, "Использование: go-trust compare --before PATH --after PATH --policy policy.json [--format text|json] [--fail-on denied|unknown|none] [--allow-network]")
}
