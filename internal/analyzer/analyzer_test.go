package analyzer

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/go-trust/internal/collector"
	"example.com/go-trust/internal/model"
	"example.com/go-trust/internal/policy"
)

func TestEndToEndLocalProjects(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name             string
		wantDenied       int
		wantUnknown      int
		wantRule         string
		wantChain        string
		wantRequirements int
	}{
		{name: "01-без-изменений"},
		{name: "02-разрешённое-обновление", wantRequirements: 1},
		{name: "03-неодобренная-версия", wantDenied: 1, wantRule: "unapproved-version", wantRequirements: 1},
		{name: "04-неизвестный-модуль", wantUnknown: 1, wantRule: "unapproved-module", wantChain: "demo.test/app > corp.test/auth > partner.test/telemetry", wantRequirements: 1},
		{name: "05-запрещённая-вложенная-зависимость", wantDenied: 1, wantRule: "denied-module", wantChain: "demo.test/app > corp.test/auth > evil.test/collector", wantRequirements: 1},
		{name: "06-смена-каталога-замены", wantDenied: 1, wantRule: "changed-replacement"},
		{name: "07-изменение-требований", wantDenied: 1, wantRule: "changed-requirements", wantRequirements: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join("..", "..", "fixtures", "scenarios", tc.name)
			p, err := policy.Load(filepath.Join(dir, "policy.json"))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			b, err := collector.Collect(ctx, filepath.Join(dir, "before"), false)
			if err != nil {
				t.Fatal(err)
			}
			a, err := collector.Collect(ctx, filepath.Join(dir, "after"), false)
			if err != nil {
				t.Fatal(err)
			}
			r := Analyze(b, a, p)
			if r.Summary.Denied != tc.wantDenied || r.Summary.Unknown != tc.wantUnknown || r.Summary.RequirementChanges != tc.wantRequirements {
				t.Fatalf("unexpected summary: %+v", r.Summary)
			}
			if tc.wantRule != "" {
				found := false
				for _, f := range r.Findings {
					if f.Rule == tc.wantRule {
						found = true
						if tc.wantChain != "" && strings.Join(f.Chain, " > ") != tc.wantChain {
							t.Fatalf("wrong chain: %v", f.Chain)
						}
					}
				}
				if !found {
					t.Fatalf("missing rule %s, findings: %+v", tc.wantRule, r.Findings)
				}
			}
		})
	}
}

func TestFindChainUnreachable(t *testing.T) {
	// An absent chain should stay absent, never be manufactured.
	// The end-to-end tests above verify the reachable cases.
	dir := filepath.Join("..", "..", "fixtures", "scenarios", "01-без-изменений", "before")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s, err := collector.Collect(ctx, dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if chain := FindChain(s, "not.existing/module"); len(chain) > 0 {
		t.Fatalf("invented chain %v", chain)
	}
}

func TestRootAddsRequirementOnSelectedModule(t *testing.T) {
	root := model.Module{Path: "demo.test/app", Main: true}
	auth := model.Module{Path: "corp.test/auth", Version: "v1.0.0"}
	crypto := model.Module{Path: "corp.test/crypto", Version: "v1.0.0"}
	before := model.Snapshot{
		MainPath:     root.Path,
		Modules:      map[string]model.Module{root.Path: root, auth.Path: auth, crypto.Path: crypto},
		Requirements: []model.Edge{{From: root.ID(), To: auth.ID()}, {From: auth.ID(), To: crypto.ID()}},
	}
	after := before
	after.Requirements = append(after.Requirements, model.Edge{From: root.ID(), To: crypto.ID()})
	for _, deny := range []bool{false, true} {
		r := Analyze(before, after, policy.Policy{DenyChangedRequirements: deny})
		if len(r.Changes) != 1 || r.Summary.RequirementChanges != 1 {
			t.Fatalf("changes %+v, summary %+v", r.Changes, r.Summary)
		}
		c := r.Changes[0]
		if c.Path != root.Path || len(c.AddedRequirements) != 1 || c.AddedRequirements[0] != crypto.ID() || len(c.RemovedRequirements) != 0 {
			t.Fatalf("wrong edge delta: %+v", c)
		}
		if deny {
			if len(r.Findings) != 1 || r.Summary.Denied != 1 || r.Findings[0].Rule != "changed-requirements" {
				t.Fatalf("expected denied root change: %+v", r)
			}
		} else if len(r.Findings) != 0 {
			t.Fatalf("unexpected root finding: %+v", r.Findings)
		}
	}
}
