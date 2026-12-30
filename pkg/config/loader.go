package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/go-viper/mapstructure/v2"
	"gopkg.in/yaml.v3"
)

// FileNames are searched in this order in each directory.
var FileNames = []string{".cci-lint.yml", ".cci-lint.yaml", ".cci-lint.toml", ".cci-lint.json"}

// LoadOptions selects which configuration file is read.
type LoadOptions struct {
	// Path is an explicit file; when empty, the file is searched upward from Dir.
	Path string
	// NoConfig skips any file and returns defaults.
	NoConfig bool
	// Dir is where the upward search starts.
	Dir string
}

// Find searches dir and its parents for a configuration file.
// It returns "" when none exists.
func Find(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	for {
		for _, name := range FileNames {
			p := filepath.Join(dir, name)

			fi, err := os.Stat(p)
			if err == nil && !fi.IsDir() {
				return p, nil
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}

		dir = parent
	}
}

// Load reads, validates and decodes the configuration.
// Without a file it returns NewDefault().
func Load(opts LoadOptions) (*Config, error) {
	cfg := NewDefault()
	if opts.NoConfig {
		return cfg, nil
	}

	path := opts.Path
	if path == "" {
		found, err := Find(opts.Dir)
		if err != nil {
			return nil, err
		}

		if found == "" {
			return cfg, nil
		}

		path = found
	}

	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	if err := LoadFile(path, cfg); err != nil {
		return nil, err
	}

	cfg.ConfigFile = path

	return cfg, nil
}

// LoadFile reads one file, validates it against the JSON Schema and decodes it into cfg.
func LoadFile(path string, cfg *Config) error {
	raw, err := readRaw(path)
	if err != nil {
		return fmt.Errorf("can't read config %s: %w", path, err)
	}

	if err := Validate(raw); err != nil {
		return fmt.Errorf("invalid config %s: %w", path, err)
	}

	raw, err = expandPresets(raw)
	if err != nil {
		return fmt.Errorf("invalid config %s: %w", path, err)
	}

	if err := decode(raw, cfg); err != nil {
		return fmt.Errorf("can't decode config %s: %w", path, err)
	}

	cfg.shareLayout(raw)

	if err := cfg.Run.validate(); err != nil {
		return fmt.Errorf("invalid config %s: %w", path, err)
	}

	for _, validate := range []func() error{
		cfg.validateLinterNames, cfg.Linters.Exclusions.validate, cfg.Issues.validate, cfg.Severity.validate, cfg.Formatters.Validate,
	} {
		if err := validate(); err != nil {
			return fmt.Errorf("invalid config %s: %w", path, err)
		}
	}

	if err := cfg.Tools.validate(); err != nil {
		return fmt.Errorf("invalid config %s: %w", path, err)
	}

	return nil
}

func readRaw(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	raw := map[string]any{}

	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".yml", ".yaml":
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
	case ".toml":
		if err := toml.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
	case ".json":
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()

		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported config extension %q", ext)
	}

	if raw == nil {
		return nil, errors.New("config file is empty")
	}

	return raw, nil
}

func decode(raw map[string]any, cfg *Config) error {
	dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook:  mapstructure.StringToTimeDurationHookFunc(),
		ErrorUnused: true,
		Result:      cfg,
		TagName:     "mapstructure",
	})
	if err != nil {
		return err
	}

	return dec.Decode(raw)
}
