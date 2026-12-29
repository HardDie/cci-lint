// Package standards knows which rules of coding standards the linters check (see ADR 011).
//
// The maps have only the IDs of the rules and titles in our own words: the texts of MISRA are
// not free. A map says what is checked. It never says that code complies with a standard.
package standards

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/HardDie/cci-lint/pkg/result"
)

// Coverage is how much of a rule the linters check.
type Coverage string

const (
	// Full means that the checks find all violations that a tool can decide.
	Full Coverage = "full"
	// Partial means that they find some violations.
	Partial Coverage = "partial"
	// None means that the rule needs a manual review.
	None Coverage = "none"
)

// Standard is a coding standard and its coverage map.
type Standard struct {
	Name string `yaml:"name"`
	// Title is the full name with the edition.
	Title string `yaml:"title"`
	// Label stands before the ID of a rule in messages: "CERT" in "CERT EXP33-C".
	Label string `yaml:"label"`
	// Organization publishes the standard.
	Organization string `yaml:"organization"`
	URL          string `yaml:"url"`
	// Version is the edition, such as "2016".
	Version string `yaml:"version"`
	// Presets turn the checks on. Issues get the rules of the standard if one of them is active.
	Presets []string `yaml:"presets"`
	Rules   []Rule   `yaml:"rules"`
}

// Rule is a line of the coverage map.
type Rule struct {
	ID string `yaml:"id"`
	// Title is short and in our own words.
	Title string `yaml:"title"`
	// Category is a word of the standard, such as "required" or "recommendation".
	Category string   `yaml:"category"`
	Coverage Coverage `yaml:"coverage"`
	// Checks are "linter" or "linter:check", where the check may have "*", such as
	// "cppcheck:uninitvar" or "clang-tidy:clang-analyzer-unix.*".
	Checks []string `yaml:"checks"`
	// Unlabelled are those of Checks whose issues don't name this rule, because they don't tell
	// which of several rules they are about; optional.
	Unlabelled []string `yaml:"unlabelled"`
	// Note says what is left to do by hand; optional.
	Note string `yaml:"note"`
}

//go:embed */rules.yaml
var files embed.FS

// Names returns the names of all standards, sorted.
func Names() []string {
	entries, _ := files.ReadDir(".")

	res := make([]string, 0, len(entries))
	for _, e := range entries {
		res = append(res, e.Name())
	}

	return res
}

// Load returns a standard by name.
func Load(name string) (*Standard, error) {
	if !slices.Contains(Names(), name) {
		return nil, fmt.Errorf("unknown standard %q, want one of %s", name, strings.Join(Names(), ", "))
	}

	data, err := files.ReadFile(path.Join(name, "rules.yaml"))
	if err != nil {
		return nil, err
	}

	res := &Standard{}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(res); err != nil {
		return nil, fmt.Errorf("standard %s: %w", name, err)
	}

	if err := res.validate(name); err != nil {
		return nil, fmt.Errorf("standard %s: %w", name, err)
	}

	return res, nil
}

// ForPresets returns the standards that belong to the active presets.
func ForPresets(presets []string) ([]*Standard, error) {
	if len(presets) == 0 {
		return nil, nil
	}

	var res []*Standard

	for _, name := range Names() {
		s, err := Load(name)
		if err != nil {
			return nil, err
		}

		if slices.ContainsFunc(s.Presets, func(p string) bool { return slices.Contains(presets, p) }) {
			res = append(res, s)
		}
	}

	return res, nil
}

func (s *Standard) validate(name string) error {
	switch {
	case s.Name != name:
		return fmt.Errorf("the name is %q", s.Name)
	case s.Title == "" || s.Label == "" || s.URL == "" || s.Organization == "":
		return errors.New("title, label, url and organization are required")
	}

	seen := map[string]bool{}

	for _, r := range s.Rules {
		if r.ID == "" || r.Title == "" || r.Category == "" || seen[r.ID] {
			return fmt.Errorf("rule %q: id, title and category are required, and the id must be unique", r.ID)
		}

		seen[r.ID] = true

		for _, c := range r.Unlabelled {
			if !slices.Contains(r.Checks, c) {
				return fmt.Errorf("rule %s: unlabelled %q is not in checks", r.ID, c)
			}
		}

		switch r.Coverage {
		case Full, Partial:
			if len(r.Checks) == 0 {
				return fmt.Errorf("rule %s: coverage %q needs checks", r.ID, r.Coverage)
			}
		case None:
			if len(r.Checks) > 0 {
				return fmt.Errorf("rule %s: coverage %q has checks", r.ID, r.Coverage)
			}
		default:
			return fmt.Errorf("rule %s: unknown coverage %q", r.ID, r.Coverage)
		}
	}

	return nil
}

// checkSuffix is how the linters with many checks end their texts: "(cert-err33-c,cert-x)", "(-Wformat)".
var checkSuffix = regexp.MustCompile(`\(([^()\s]+)\)$`)

// RulesFor returns the rules that issue is about, in the order of the map.
func (s *Standard) RulesFor(issue *result.Issue) []result.Rule {
	var checks []string
	if m := checkSuffix.FindStringSubmatch(issue.Text); m != nil {
		checks = strings.Split(m[1], ",")
	}

	var res []result.Rule

	for _, r := range s.Rules {
		if slices.ContainsFunc(r.Checks, func(spec string) bool {
			return !slices.Contains(r.Unlabelled, spec) &&
				(matches(spec, issue.FromLinter, checks) || matchesAny(spec, issue.Checks))
		}) {
			res = append(res, result.Rule{Standard: s.Name, ID: r.ID, Label: s.Label + " " + r.ID})
		}
	}

	return res
}

// matchesAny is for issues of named linters. Checks are such as "cppcheck:uninitvar".
func matchesAny(spec string, checks []string) bool {
	return slices.ContainsFunc(checks, func(c string) bool {
		tool, check, _ := strings.Cut(c, ":")
		return matches(spec, tool, []string{check})
	})
}

func matches(spec, linter string, checks []string) bool {
	name, pattern, some := strings.Cut(spec, ":")
	if name != linter {
		return false
	}

	return !some || slices.ContainsFunc(checks, func(c string) bool { return glob(pattern, c) })
}

// glob reports whether name matches pattern, in which "*" stands for any text.
func glob(pattern, name string) bool {
	first, rest, star := strings.Cut(pattern, "*")
	if !star {
		return pattern == name
	}

	name, ok := strings.CutPrefix(name, first)
	if !ok {
		return false
	}

	for i := 0; i <= len(name); i++ {
		if glob(rest, name[i:]) {
			return true
		}
	}

	return false
}
