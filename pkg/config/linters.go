package config

// Linter groups usable in "linters.default".
const (
	GroupStandard = "standard"
	GroupFast     = "fast"
	GroupAll      = "all"
	GroupNone     = "none"
)

// Groups lists every valid value of "linters.default".
var Groups = []string{GroupStandard, GroupFast, GroupAll, GroupNone}

// Values of "linters.exclusions.generated".
const (
	GeneratedLax     = "lax"
	GeneratedStrict  = "strict"
	GeneratedDisable = "disable"
)

// Linters holds the "linters" section.
type Linters struct {
	Default  string          `mapstructure:"default"`
	Enable   []string        `mapstructure:"enable"`
	Disable  []string        `mapstructure:"disable"`
	Settings LintersSettings `mapstructure:"settings"`
	// Custom has the plugins by linter name (see ADR 005). They run only if Enable names them.
	Custom map[string]CustomLinter `mapstructure:"custom"`
	// Exclusions select files that are not linted.
	Exclusions Exclusions `mapstructure:"exclusions"`
}

// Exclusions holds the "linters.exclusions" section.
type Exclusions struct {
	// Generated is how generated files are detected: lax, strict or disable.
	Generated string `mapstructure:"generated"`
	// Paths are regexes; issues in matching files are dropped. The files are still linted.
	Paths []string `mapstructure:"paths"`
	// Rules drop issues that match all fields of one rule.
	Rules []ExclusionRule `mapstructure:"rules"`
	// WarnUnused logs paths and rules that matched nothing.
	WarnUnused bool `mapstructure:"warn-unused"`
}

// IssueMatch selects issues. Empty fields match everything, the others must all match.
type IssueMatch struct {
	Linters []string `mapstructure:"linters"`
	// Path and PathExcept are regexes on the path relative to the config's directory;
	// the second one must not match.
	Path       string `mapstructure:"path"`
	PathExcept string `mapstructure:"path-except"`
	// Text is a regex on the text of the issue.
	Text string `mapstructure:"text"`
	// Source is a regex on the source line of the issue.
	Source string `mapstructure:"source"`
}

// ExclusionRule drops the issues that it matches.
type ExclusionRule struct {
	IssueMatch `mapstructure:",squash"`
}
