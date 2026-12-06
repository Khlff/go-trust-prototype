package policy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern, value string
		want           bool
	}{
		{"corp.test/*", "corp.test/core/auth", true},
		{"corp.test/auth", "corp.test/auth", true},
		{"corp.test/auth", "corp.test/auth2", false},
		{"corp.test/*", "evil.test/auth", false},
		{"*", "x.y/a/b", true},
		{"corp.test/auth", "CORP.test/auth", false},
	}
	for _, tc := range cases {
		if got := Match(tc.pattern, tc.value); got != tc.want {
			t.Errorf("Match(%q,%q)=%v; want %v", tc.pattern, tc.value, got, tc.want)
		}
	}
}

func TestApprovedVersionsOverlap(t *testing.T) {
	p := Policy{ApprovedVersions: map[string][]string{
		"corp.test/*":    {"v1.0.0", "v1.1.0"},
		"corp.test/auth": {"v1.0.0"},
	}}
	for _, tc := range []struct {
		version string
		allowed bool
	}{
		{"v1.0.0", true},
		{"v1.1.0", false},
	} {
		allowed, applies := ApprovedVersion(p, "corp.test/auth", tc.version)
		if !applies || allowed != tc.allowed {
			t.Errorf("ApprovedVersion(%q)=(%v,%v)", tc.version, allowed, applies)
		}
	}
}

func TestLoadRequiresOneJSONObject(t *testing.T) {
	for _, tc := range []struct {
		data  string
		valid bool
	}{
		{"{} \n", true},
		{"{} garbage", false},
		{"{} {}", false},
		{"null", false},
	} {
		path := filepath.Join(t.TempDir(), "policy.json")
		if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); (err == nil) != tc.valid {
			t.Errorf("Load(%q): %v", tc.data, err)
		}
	}
}
