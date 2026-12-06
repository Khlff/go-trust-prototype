package model

import "fmt"

type Replacement struct {
	Path    string `json:"path"`
	Version string `json:"version,omitempty"`
}

func (r *Replacement) String() string {
	if r == nil {
		return ""
	}
	if r.Version == "" {
		return r.Path
	}
	return r.Path + "@" + r.Version
}

type Module struct {
	Path    string       `json:"path"`
	Version string       `json:"version,omitempty"`
	Main    bool         `json:"main,omitempty"`
	Replace *Replacement `json:"replace,omitempty"`
}

func (m Module) ID() string {
	if m.Version == "" {
		return m.Path
	}
	return fmt.Sprintf("%s@%s", m.Path, m.Version)
}

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type Snapshot struct {
	Project      string            `json:"project"`
	MainPath     string            `json:"main_path"`
	Modules      map[string]Module `json:"modules"`
	Requirements []Edge            `json:"requirements"`
}

type Change struct {
	AddedRequirements   []string `json:"added_requirements,omitempty"`
	RemovedRequirements []string `json:"removed_requirements,omitempty"`
	Type                string   `json:"type"`
	Path                string   `json:"path"`
	Before              *Module  `json:"before,omitempty"`
	After               *Module  `json:"after,omitempty"`
}

type Finding struct {
	Rule    string   `json:"rule"`
	Status  string   `json:"status"`
	Module  string   `json:"module"`
	Version string   `json:"version,omitempty"`
	Details string   `json:"details"`
	Chain   []string `json:"chain,omitempty"`
}

type Summary struct {
	Added              int `json:"added"`
	Removed            int `json:"removed"`
	Updated            int `json:"updated"`
	ReplacementChanges int `json:"replacement_changes"`
	RequirementChanges int `json:"requirement_changes"`
	Denied             int `json:"denied"`
	Unknown            int `json:"unknown"`
	Allowed            int `json:"allowed"`
}

type Report struct {
	Before   string    `json:"before"`
	After    string    `json:"after"`
	Summary  Summary   `json:"summary"`
	Changes  []Change  `json:"changes"`
	Findings []Finding `json:"findings"`
}
