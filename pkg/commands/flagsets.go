package commands

import (
	"github.com/spf13/pflag"

	"github.com/HardDie/cci-lint/pkg/config"
)

// lintersFlags are shared by "run" and "linters".
type lintersFlags struct {
	defaultGroup string
	enable       []string
	disable      []string
}

func (f *lintersFlags) register(fs *pflag.FlagSet) {
	fs.StringVar(&f.defaultGroup, "default", "", "Default set of linters: standard, fast, all, none")
	fs.StringSliceVarP(&f.enable, "enable", "E", nil, "Enable linters (added to linters.enable)")
	fs.StringSliceVarP(&f.disable, "disable", "D", nil, "Disable linters (added to linters.disable)")
}

// apply overrides the config with flags the user actually set.
func (f *lintersFlags) apply(fs *pflag.FlagSet, cfg *config.Config) {
	if fs.Changed("default") {
		cfg.Linters.Default = f.defaultGroup
	}

	if fs.Changed("enable") {
		cfg.Linters.Enable = append(cfg.Linters.Enable, f.enable...)
	}

	if fs.Changed("disable") {
		cfg.Linters.Disable = append(cfg.Linters.Disable, f.disable...)
	}
}
