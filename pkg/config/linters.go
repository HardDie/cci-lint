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

// Linters holds the "linters" section.
type Linters struct {
	Default  string          `mapstructure:"default"`
	Enable   []string        `mapstructure:"enable"`
	Disable  []string        `mapstructure:"disable"`
	Settings LintersSettings `mapstructure:"settings"`
}
