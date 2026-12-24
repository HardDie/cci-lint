// Package lintersdb is the linter registry (see ADR 005).
package lintersdb

import (
	"fmt"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

// Builder produces registry entries. Built-in linters and, later, plugins are builders.
type Builder interface {
	Build(cfg *config.Config) ([]*linter.Config, error)
}

// Manager knows every linter and which ones the config enables.
type Manager struct {
	cfg     *config.Config
	linters []*linter.Config
	byName  map[string]*linter.Config
}

// NewManager builds all linters from the builders.
func NewManager(cfg *config.Config, builders ...Builder) (*Manager, error) {
	m := &Manager{cfg: cfg, byName: map[string]*linter.Config{}}

	for _, b := range builders {
		lcs, err := b.Build(cfg)
		if err != nil {
			return nil, err
		}

		for _, lc := range lcs {
			if _, dup := m.byName[lc.Name()]; dup {
				return nil, fmt.Errorf("linter %q is registered twice", lc.Name())
			}

			m.byName[lc.Name()] = lc
			m.linters = append(m.linters, lc)
		}
	}

	return m, nil
}

// GetAllSupportedLinterConfigs returns every registered linter in registration order.
func (m *Manager) GetAllSupportedLinterConfigs() []*linter.Config {
	return m.linters
}

// GetLinterConfig returns the linter with the given name, or nil.
func (m *Manager) GetLinterConfig(name string) *linter.Config {
	return m.byName[name]
}

// GetEnabledLinters validates the "linters" section and returns enabled linters sorted by name.
func (m *Manager) GetEnabledLinters() ([]*linter.Config, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}

	enabled := map[string]*linter.Config{}

	group := m.cfg.Linters.Default
	if group == "" {
		group = config.GroupStandard
	}

	for _, lc := range m.linters {
		switch group {
		case config.GroupAll:
			enabled[lc.Name()] = lc
		case config.GroupNone:
		default:
			if lc.InGroup(group) {
				enabled[lc.Name()] = lc
			}
		}
	}

	for _, name := range m.cfg.Linters.Enable {
		enabled[name] = m.byName[name]
	}

	for _, name := range m.cfg.Linters.Disable {
		delete(enabled, name)
	}

	result := make([]*linter.Config, 0, len(enabled))
	for _, lc := range enabled {
		result = append(result, lc)
	}

	slices.SortFunc(result, func(a, b *linter.Config) int {
		return strings.Compare(a.Name(), b.Name())
	})

	return result, nil
}

func (m *Manager) validate() error {
	ls := m.cfg.Linters

	if ls.Default != "" && !slices.Contains(config.Groups, ls.Default) {
		return fmt.Errorf("linters.default: unknown value %q, want one of %s",
			ls.Default, strings.Join(config.Groups, ", "))
	}

	for _, name := range ls.Enable {
		if m.byName[name] == nil {
			return fmt.Errorf("linters.enable: unknown linter %q", name)
		}
	}

	for _, name := range ls.Disable {
		if m.byName[name] == nil {
			return fmt.Errorf("linters.disable: unknown linter %q", name)
		}

		if slices.Contains(ls.Enable, name) {
			return fmt.Errorf("linter %q is both enabled and disabled", name)
		}
	}

	return nil
}
