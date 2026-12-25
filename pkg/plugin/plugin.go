// Package plugin is where Go modules add linters to a binary made by "cci-lint custom" (see ADR 005).
//
// A plugin registers itself when its package is imported:
//
//	func init() { plugin.Register("no-goto", New) }
//
//	func New(settings map[string]any) (*linter.Config, error) {
//		return linter.NewConfig(ccanalysis.NewLinter(&ccanalysis.Analyzer{Name: "no-goto", ...})), nil
//	}
package plugin

import (
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/go-viper/mapstructure/v2"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

// New builds the linter from "linters.custom.<name>.settings", which is nil if there are none.
// The linter must have the name that the plugin is registered with.
type New func(settings map[string]any) (*linter.Config, error)

var (
	mu      sync.Mutex
	plugins = map[string]New{}
)

// Register adds a plugin. It panics if the name is taken: call it from init.
func Register(name string, create New) {
	mu.Lock()
	defer mu.Unlock()

	if name == "" || create == nil {
		panic("plugin: Register needs a name and a function")
	}

	if _, dup := plugins[name]; dup {
		panic(fmt.Sprintf("plugin: %q is registered twice", name))
	}

	plugins[name] = create
}

// Get returns the plugin with that name, or nil.
func Get(name string) New {
	mu.Lock()
	defer mu.Unlock()

	return plugins[name]
}

// Names returns the names of all plugins in this binary, sorted.
func Names() []string {
	mu.Lock()
	defer mu.Unlock()

	return slices.Sorted(maps.Keys(plugins))
}

// DecodeSettings fills target, a pointer to a struct, from settings. Fields are matched by their
// "mapstructure" tags or names. A setting without a field is an error, so typos are found.
func DecodeSettings(settings map[string]any, target any) error {
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook:  mapstructure.StringToTimeDurationHookFunc(),
		ErrorUnused: true,
		Result:      target,
	})
	if err != nil {
		return err
	}

	return dec.Decode(settings)
}
