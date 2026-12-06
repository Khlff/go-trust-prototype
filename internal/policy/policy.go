package policy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

type Policy struct {
	AllowedModules          []string            `json:"allowed_modules"`
	DeniedModules           []string            `json:"denied_modules"`
	ApprovedVersions        map[string][]string `json:"approved_versions"`
	AllowLocalReplacements  bool                `json:"allow_local_replacements"`
	DenyChangedReplacements bool                `json:"deny_changed_replacements"`
	DenyChangedRequirements bool                `json:"deny_changed_requirements"`
}

func Load(path string) (Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, err
	}
	var p *Policy
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return Policy{}, fmt.Errorf("decode policy: %w", err)
	}
	if p == nil {
		return Policy{}, fmt.Errorf("policy must be a JSON object")
	}
	if _, err := d.Token(); err != io.EOF {
		return Policy{}, fmt.Errorf("unexpected data after policy object")
	}
	for _, s := range append(append([]string{}, p.AllowedModules...), p.DeniedModules...) {
		if err := validatePattern(s); err != nil {
			return Policy{}, err
		}
	}
	for s := range p.ApprovedVersions {
		if err := validatePattern(s); err != nil {
			return Policy{}, err
		}
	}
	return *p, nil
}
func validatePattern(s string) error {
	if s == "" {
		return fmt.Errorf("empty module pattern")
	}
	return nil
}

// Match treats '*' as matching any sequence (including '/'), e.g. corp.test/*.
// Module-path identity and downloaded origin are different concepts.
func Match(pattern, value string) bool {
	r := regexp.QuoteMeta(pattern)
	r = strings.ReplaceAll(r, `\*`, ".*")
	return regexp.MustCompile("^" + r + "$").MatchString(value)
}
func Any(patterns []string, value string) bool {
	for _, s := range patterns {
		if Match(s, value) {
			return true
		}
	}
	return false
}
func ApprovedVersion(p Policy, path, version string) (bool, bool) {
	exists, approved := false, true
	for pattern, versions := range p.ApprovedVersions {
		if !Match(pattern, path) {
			continue
		}
		exists = true
		allowedByRule := false
		for _, v := range versions {
			if v == version {
				allowedByRule = true
				break
			}
		}
		// If multiple patterns match, all their restrictions must be satisfied.
		approved = approved && allowedByRule
	}
	return approved, exists
}
