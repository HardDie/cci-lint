package config

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	schemafiles "github.com/HardDie/cci-lint/jsonschema"
)

// Values of CustomLinter.Type.
const (
	// CustomModule is a Go module in a binary made by "cci-lint custom".
	CustomModule = "module"
	// CustomProcess is a program that speaks JSON on stdin and stdout.
	CustomProcess = "process"
)

// CustomLinter is a plugin in "linters.custom".
type CustomLinter struct {
	// Type is CustomModule or CustomProcess.
	Type string `mapstructure:"type"`
	// Path is the program of a process: a name on PATH, or a path relative to the config's directory.
	Path string `mapstructure:"path"`
	// Args are the arguments of the program.
	Args []string `mapstructure:"args"`
	// CompilerFlags gives the program the compiler calls of each file.
	CompilerFlags bool `mapstructure:"compiler-flags"`
	// Timeout is how long the program may take; 0 means any time.
	Timeout     time.Duration `mapstructure:"timeout"`
	Description string        `mapstructure:"description"`
	OriginalURL string        `mapstructure:"original-url"`
	// Settings are passed to the plugin as they are.
	Settings map[string]any `mapstructure:"settings"`
}

// builtinNames returns $defs.linterName and $defs.formatterName of the schema.
var builtinNames = sync.OnceValues(func() ([]string, error) {
	type names struct {
		Enum []string `json:"enum"`
	}

	var doc struct {
		Defs struct {
			LinterName    names `json:"linterName"`
			FormatterName names `json:"formatterName"`
		} `json:"$defs"`
	}

	if err := json.Unmarshal(schemafiles.Schema, &doc); err != nil {
		return nil, err
	}

	return slices.Concat(doc.Defs.LinterName.Enum, doc.Defs.FormatterName.Enum), nil
})

// issueSourceTypecheck is linter.Typecheck, which this package can't import.
const issueSourceTypecheck = "typecheck"

// validateLinterNames checks what the JSON Schema can't: that names which are not built in
// are in "linters.custom", and which keys the type of a plugin allows.
func (c *Config) validateLinterNames() error {
	builtin, err := builtinNames()
	if err != nil {
		return err
	}

	custom := c.Linters.Custom

	for _, name := range slices.Sorted(maps.Keys(custom)) {
		if name == issueSourceTypecheck || slices.Contains(builtin, name) {
			return fmt.Errorf("linters.custom.%s: this name is taken by cci-lint", name)
		}

		l := custom[name]

		if l.Type == CustomProcess && l.Path == "" {
			return fmt.Errorf("linters.custom.%s: type %q needs \"path\"", name, CustomProcess)
		}

		if l.Type != CustomProcess && (l.Path != "" || len(l.Args) > 0 || l.CompilerFlags || l.Timeout != 0) {
			return fmt.Errorf("linters.custom.%s: \"path\", \"args\", \"compiler-flags\" and \"timeout\" need type %q", name, CustomProcess)
		}
	}

	check := func(key string, names []string) error {
		for _, name := range names {
			if _, ok := custom[name]; !ok && !slices.Contains(builtin, name) && name != issueSourceTypecheck {
				return fmt.Errorf("%s: unknown linter %q", key, name)
			}
		}

		return nil
	}

	if err := check("linters.enable", c.Linters.Enable); err != nil {
		return err
	}

	if err := check("linters.disable", c.Linters.Disable); err != nil {
		return err
	}

	for i, r := range c.Linters.Exclusions.Rules {
		if err := check(fmt.Sprintf("linters.exclusions.rules[%d]", i), r.Linters); err != nil {
			return err
		}
	}

	for i, r := range c.Severity.Rules {
		if err := check(fmt.Sprintf("severity.rules[%d]", i), r.Linters); err != nil {
			return err
		}
	}

	return nil
}
