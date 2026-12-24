package config

import (
	"fmt"
	"regexp"
)

// Issues holds the "issues" section: which of the found issues are reported.
type Issues struct {
	// MaxPerLinter is the most issues of one linter; 0 means all.
	MaxPerLinter int `mapstructure:"max-issues-per-linter"`
	// MaxSame is the most issues with the same text; 0 means all.
	MaxSame int `mapstructure:"max-same-issues"`
	// UniqByLine keeps one issue per line.
	UniqByLine bool `mapstructure:"uniq-by-line"`

	// The diff modes. At most one is set.

	// New is for uncommitted changes, untracked files included.
	New bool `mapstructure:"new"`
	// Staged is for the changes in the git index.
	Staged bool `mapstructure:"staged"`
	// NewFromRev is a revision; changes since then count.
	NewFromRev string `mapstructure:"new-from-rev"`
	// NewFromMergeBase is a branch; changes since the merge base with it count.
	NewFromMergeBase string `mapstructure:"new-from-merge-base"`
	// NewFromPatch is a file with a unified diff, relative to the config's directory.
	NewFromPatch string `mapstructure:"new-from-patch"`

	// WholeFiles keeps all issues in changed files, not only those on changed lines.
	WholeFiles bool `mapstructure:"whole-files"`
	// Fix makes the changes that linters suggest.
	Fix bool `mapstructure:"fix"`
}

// ClearDiffMode turns all diff modes off.
func (i *Issues) ClearDiffMode() {
	i.New, i.Staged, i.NewFromRev, i.NewFromMergeBase, i.NewFromPatch = false, false, "", "", ""
}

// DiffModes returns the names of the diff modes that are set.
func (i *Issues) DiffModes() []string {
	var res []string

	for _, m := range []struct {
		name string
		on   bool
	}{
		{"new", i.New}, {"staged", i.Staged}, {"new-from-rev", i.NewFromRev != ""},
		{"new-from-merge-base", i.NewFromMergeBase != ""}, {"new-from-patch", i.NewFromPatch != ""},
	} {
		if m.on {
			res = append(res, m.name)
		}
	}

	return res
}

// SeverityLinter as a severity keeps the one that the linter gave.
const SeverityLinter = "@linter"

// Severity holds the "severity" section.
type Severity struct {
	// Default is the severity of issues that no rule matches; SeverityLinter keeps theirs.
	Default string `mapstructure:"default"`
	// Rules set the severity of the issues they match; the first match wins.
	Rules []SeverityRule `mapstructure:"rules"`
}

// SeverityRule sets the severity of the issues that it matches.
type SeverityRule struct {
	IssueMatch `mapstructure:",squash"`
	Severity   string `mapstructure:"severity"`
}

func (m *IssueMatch) validate() error {
	for _, f := range []struct{ name, re string }{
		{"path", m.Path}, {"path-except", m.PathExcept}, {"text", m.Text}, {"source", m.Source},
	} {
		if _, err := regexp.Compile(f.re); err != nil {
			return fmt.Errorf("%s %q: %w", f.name, f.re, err)
		}
	}

	return nil
}

// fields counts what is set. Path and PathExcept are one.
func (m *IssueMatch) fields() int {
	n := 0

	for _, set := range []bool{len(m.Linters) > 0, m.Path != "" || m.PathExcept != "", m.Text != "", m.Source != ""} {
		if set {
			n++
		}
	}

	return n
}

func (e *Exclusions) validate() error {
	for _, p := range e.Paths {
		if _, err := regexp.Compile(p); err != nil {
			return fmt.Errorf("linters.exclusions.paths %q: %w", p, err)
		}
	}

	for i := range e.Rules {
		r := &e.Rules[i]
		if err := r.validate(); err != nil {
			return fmt.Errorf("linters.exclusions.rules #%d: %w", i+1, err)
		}

		// A linter alone is disabled with linters.disable, and a path belongs to paths.
		if r.fields() < 2 {
			return fmt.Errorf("linters.exclusions.rules #%d: set at least two of linters, path or path-except, text, source", i+1)
		}
	}

	return nil
}

func (s *Severity) validate() error {
	for i := range s.Rules {
		r := &s.Rules[i]
		if err := r.validate(); err != nil {
			return fmt.Errorf("severity.rules #%d: %w", i+1, err)
		}

		if r.fields() == 0 {
			return fmt.Errorf("severity.rules #%d: it matches every issue, use severity.default", i+1)
		}
	}

	return nil
}

func (i *Issues) validate() error {
	if modes := i.DiffModes(); len(modes) > 1 {
		return fmt.Errorf("issues: only one diff mode can be set, got %q", modes)
	}

	return nil
}
