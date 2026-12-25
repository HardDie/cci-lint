package lintersdb

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/cclinters/processplugin"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/plugin"
)

// PluginBuilder builds the linters of "linters.custom". They are in no group.
type PluginBuilder struct{}

// NewPluginBuilder returns the builder of plugins.
func NewPluginBuilder() *PluginBuilder { return &PluginBuilder{} }

// Build returns the plugins of cfg, sorted by name.
func (PluginBuilder) Build(cfg *config.Config) ([]*linter.Config, error) {
	if cfg == nil {
		return nil, nil
	}

	var res []*linter.Config

	for _, name := range slices.Sorted(maps.Keys(cfg.Linters.Custom)) {
		custom := cfg.Linters.Custom[name]

		lc, err := buildPlugin(name, &custom)
		if err != nil {
			return nil, fmt.Errorf("linters.custom.%s: %w", name, err)
		}

		if custom.OriginalURL != "" {
			lc.WithURL(custom.OriginalURL)
		}

		res = append(res, lc)
	}

	return res, nil
}

func buildPlugin(name string, custom *config.CustomLinter) (*linter.Config, error) {
	if custom.Type == config.CustomProcess {
		lc := linter.NewConfig(processplugin.New(name, custom))
		if custom.CompilerFlags {
			lc.WithCompilerFlags()
		}

		return lc, nil
	}

	create := plugin.Get(name)
	if create == nil {
		has := "no plugins"
		if names := plugin.Names(); len(names) > 0 {
			has = "only " + strings.Join(names, ", ")
		}

		return nil, fmt.Errorf("this binary has %s; build one with the plugin with \"cci-lint custom\"", has)
	}

	lc, err := create(custom.Settings)
	if err != nil {
		return nil, err
	}

	if lc == nil || lc.Linter == nil {
		return nil, errors.New("the plugin returned no linter")
	}

	if lc.Name() != name {
		return nil, fmt.Errorf("the plugin returned a linter with the name %q", lc.Name())
	}

	return lc, nil
}
