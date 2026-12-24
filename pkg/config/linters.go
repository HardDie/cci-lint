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
	// Exclusions select files that are not linted.
	Exclusions Exclusions `mapstructure:"exclusions"`
}

// Exclusions holds the "linters.exclusions" section.
type Exclusions struct {
	// Generated is how generated files are detected: lax, strict or disable.
	Generated string `mapstructure:"generated"`
}
