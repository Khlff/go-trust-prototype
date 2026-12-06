// Package collector extracts module versions and requirements using the installed Go toolchain.
// It does not infer download provenance from a module path or go.sum.
package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"example.com/go-trust/internal/model"
)

type goModule struct {
	Path    string
	Version string
	Main    bool
	Replace *goModule
	Error   *struct{ Err string }
}

// Collect reads the effective module build list and requirement graph.
// Network access is disabled by default. Workspace mode is explicitly disabled
// to avoid changing results based on a caller's ambient go.work.
func Collect(ctx context.Context, project string, allowNetwork bool) (model.Snapshot, error) {
	abs, err := filepath.Abs(project)
	if err != nil {
		return model.Snapshot{}, err
	}
	if _, err := os.Stat(filepath.Join(abs, "go.mod")); err != nil {
		return model.Snapshot{}, fmt.Errorf("go.mod: %w", err)
	}
	modOutput, err := runGo(ctx, abs, allowNetwork, "list", "-m", "-json", "all")
	if err != nil {
		return model.Snapshot{}, fmt.Errorf("collecting selected modules: %w", err)
	}
	modules := make(map[string]model.Module)
	var mainPath string
	decoder := json.NewDecoder(bytes.NewReader(modOutput))
	for {
		var raw goModule
		if err := decoder.Decode(&raw); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return model.Snapshot{}, fmt.Errorf("decode go list output: %w", err)
		}
		if raw.Path == "" {
			return model.Snapshot{}, errors.New("Go returned an empty module path")
		}
		if raw.Error != nil {
			return model.Snapshot{}, fmt.Errorf("module %s: %s", raw.Path, raw.Error.Err)
		}
		m := model.Module{Path: raw.Path, Version: raw.Version, Main: raw.Main}
		if raw.Replace != nil {
			m.Replace = &model.Replacement{Path: raw.Replace.Path, Version: raw.Replace.Version}
		}
		modules[m.Path] = m
		if m.Main {
			mainPath = m.Path
		}
	}
	if mainPath == "" {
		return model.Snapshot{}, errors.New("main module not found")
	}
	graphOutput, err := runGo(ctx, abs, allowNetwork, "mod", "graph")
	if err != nil {
		return model.Snapshot{}, fmt.Errorf("collecting requirements graph: %w", err)
	}
	var edges []model.Edge
	for _, line := range strings.Split(strings.TrimSpace(string(graphOutput)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 2 {
			return model.Snapshot{}, fmt.Errorf("unrecognized go mod graph line: %q", line)
		}
		edges = append(edges, model.Edge{From: parts[0], To: parts[1]})
	}
	if len(modules) == 0 {
		return model.Snapshot{}, errors.New("no selected modules returned")
	}
	return model.Snapshot{Project: abs, MainPath: mainPath, Modules: modules, Requirements: edges}, nil
}

func runGo(ctx context.Context, dir string, allowNetwork bool, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	// os/exec uses the last value for duplicate environment keys.
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS=")
	if !allowNetwork {
		cmd.Env = append(cmd.Env, "GOPROXY=off", "GOSUMDB=off", "GONOPROXY=none", "GOVCS=*:off")
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
