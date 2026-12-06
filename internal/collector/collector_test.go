package collector

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOfflineOverridesPrivateModuleSettings(t *testing.T) {
	t.Setenv("GOPRIVATE", "corp.test")
	t.Setenv("GONOPROXY", "corp.test")
	t.Setenv("GOVCS", "private:all")
	for _, tc := range []struct {
		network bool
		want    string
	}{
		{false, "none *:off"},
		{true, "corp.test private:all"},
	} {
		out, err := runGo(context.Background(), t.TempDir(), tc.network, "env", "GONOPROXY", "GOVCS")
		if err != nil || strings.Join(strings.Fields(string(out)), " ") != tc.want {
			t.Fatalf("allow-network=%v: output %q, err %v", tc.network, out, err)
		}
	}
}

func TestCollectWithGoWarningOnStderr(t *testing.T) {
	t.Setenv("GOPATH", runtime.GOROOT())
	t.Setenv("GOMODCACHE", t.TempDir())
	dir := filepath.Join("..", "..", "fixtures", "scenarios", "01-без-изменений", "before")
	s, err := Collect(context.Background(), dir, false)
	if err != nil || s.MainPath != "demo.test/app" {
		t.Fatalf("main module %q, err %v", s.MainPath, err)
	}
}
