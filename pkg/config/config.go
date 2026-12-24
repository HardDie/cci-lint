// Package config defines the .cci-lint.yml structure and its loader.
package config

// Version is the only supported value of the top-level "version" key.
const Version = "1"

// Config is the whole configuration file (see ADR 006).
type Config struct {
	Version string  `mapstructure:"version"`
	Run     Run     `mapstructure:"run"`
	Linters Linters `mapstructure:"linters"`
	Output  Output  `mapstructure:"output"`

	// ConfigFile is the absolute path of the loaded file, or "" when defaults are used.
	ConfigFile string `mapstructure:"-"`
}

// NewDefault returns the configuration used when no file is found.
// A loaded file overrides only the keys it sets.
func NewDefault() *Config {
	return &Config{
		Version: Version,
		Linters: Linters{
			Default: GroupStandard,
			Settings: LintersSettings{
				LineLength: LineLengthSettings{Max: 120, TabWidth: 1},
			},
		},
	}
}
