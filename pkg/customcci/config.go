// Package customcci builds cci-lint binaries with Go plugins: "cci-lint custom" (see ADR 005).
package customcci

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// cciModule is the module path of cci-lint.
const cciModule = "github.com/HardDie/cci-lint"

// DefaultName is the name of the binary if the file has none.
const DefaultName = "custom-cci"

// FileNames are the names of the config file, in the order they are tried.
var FileNames = []string{".custom-cci.yml", ".custom-cci.yaml", ".custom-cci.json"}

// ErrNoConfig means that the directory has no config file.
var ErrNoConfig = errors.New("no " + FileNames[0] + " in this directory")

// Config is .custom-cci.yml. The fields are those of .custom-gcl.yml of golangci-lint, and Path.
type Config struct {
	// Version is the version of cci-lint to build. Path is a directory with its source instead.
	Version string `yaml:"version"`
	Path    string `yaml:"path"`
	// Name is the name of the binary, without ".exe".
	Name string `yaml:"name"`
	// Destination is the directory of the binary.
	Destination string   `yaml:"destination"`
	Plugins     []Plugin `yaml:"plugins"`
}

// Plugin is a Go module with a plugin.
type Plugin struct {
	Module string `yaml:"module"`
	// Import is the package to import; "" means the one at the root of the module.
	Import string `yaml:"import"`
	// Version is the version of the module. Path is a directory with its source instead.
	Version string `yaml:"version"`
	Path    string `yaml:"path"`
}

// importPath returns the package to import.
func (p *Plugin) importPath() string {
	if p.Import != "" {
		return p.Import
	}

	return p.Module
}

// Load reads the config file in dir. Relative directories in it are relative to dir.
func Load(dir string) (*Config, error) {
	for _, name := range FileNames {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return nil, err
		}

		cfg, err := parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}

		return cfg, nil
	}

	return nil, ErrNoConfig
}

var unknownField = regexp.MustCompile(`field (.+) not found in type \S+`)

// parse decodes YAML, and JSON, which is a part of it.
func parse(data []byte) (*Config, error) {
	cfg := &Config{Name: DefaultName, Destination: "."}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
		return nil, errors.New(unknownField.ReplaceAllString(err.Error(), `unknown key "$1"`))
	}

	return cfg, nil
}

// These also keep everything out that has a meaning in Go source, go.mod or linker flags.
var (
	nameRE    = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*$`)
	importRE  = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._~-]*(/[A-Za-z0-9._~-]+)*$`)
	versionRE = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?(\+incompatible)?$`)
)

// firstVersion is the first release with plugins; there is only one before it.
const firstVersion, versionWithoutPlugins = "v0.2.0", "v0.1.0"

func (c *Config) validate() error {
	switch {
	case !nameRE.MatchString(c.Name):
		return fmt.Errorf("name: %q is not a file name of letters, digits, \".\", \"_\" and \"-\"", c.Name)
	case c.Destination == "":
		return errors.New("destination: must not be empty")
	case len(c.Plugins) == 0:
		return errors.New("plugins: at least one is needed")
	case c.Version == versionWithoutPlugins:
		return fmt.Errorf("version: cci-lint %s has no plugins, use %s or later", c.Version, firstVersion)
	}

	if err := validateSource(c.Version, c.Path); err != nil {
		return err
	}

	var (
		sources = map[string]Plugin{}
		imports = map[string]bool{}
	)

	for i, p := range c.Plugins {
		if err := p.validate(); err != nil {
			return fmt.Errorf("plugins[%d]: %w", i, err)
		}

		// One module may have several plugins, but only one version of it can be linked.
		first, seen := sources[p.Module]
		if seen && (first.Version != p.Version || first.Path != p.Path) {
			return fmt.Errorf("plugins[%d]: module %s is listed with another version or path", i, p.Module)
		}

		if imports[p.importPath()] {
			return fmt.Errorf("plugins[%d]: %s is listed twice", i, p.importPath())
		}

		sources[p.Module] = p
		imports[p.importPath()] = true
	}

	return nil
}

func (p *Plugin) validate() error {
	switch {
	case p.Module == "":
		return errors.New("module: is required")
	case !importRE.MatchString(p.Module):
		return fmt.Errorf("module: %q is not a module path", p.Module)
	case p.Module == cciModule:
		return errors.New("module: this is cci-lint itself")
	case p.Import != "" && !importRE.MatchString(p.Import):
		return fmt.Errorf("import: %q is not a package path", p.Import)
	case p.Import != "" && p.Import != p.Module && !strings.HasPrefix(p.Import, p.Module+"/"):
		return fmt.Errorf("import: %s is not in the module %s", p.Import, p.Module)
	}

	return validateSource(p.Version, p.Path)
}

// validateSource checks that a module has either a version or a path.
func validateSource(version, path string) error {
	switch {
	case version == "" && path == "":
		return errors.New("version: is required, or path for a local directory")
	case version != "" && path != "":
		return errors.New("version and path can't be used together")
	case version != "" && !versionRE.MatchString(version):
		return fmt.Errorf("version: %q is not a full version such as v1.2.3", version)
	}

	return nil
}
