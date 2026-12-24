package config

import (
	"fmt"
	"maps"
	"slices"
)

// Values of "tools.<name>.source".
const (
	// SourceManaged is a pinned build from the cache.
	SourceManaged = "managed"
	// SourceSystem is the first match on PATH.
	SourceSystem = "system"
	// SourcePath is the binary at "tools.<name>.path".
	SourcePath = "path"
)

// Tools holds the "tools" section.
type Tools struct {
	// AutoInstall lets "run" download missing managed tools.
	AutoInstall bool `mapstructure:"auto-install"`
	// ByName has the tools that the file sets; the schema limits the names.
	// Use Tool to get one with its defaults.
	ByName map[string]Tool `mapstructure:",remain"`
}

// Tool says which binary of an external tool to use.
type Tool struct {
	// Version is a full version or its leading part, such as "23"; "" means the default release
	// for SourceManaged and any version for the other sources.
	Version string `mapstructure:"version"`
	// Source is SourceManaged, SourceSystem or SourcePath.
	Source string `mapstructure:"source"`
	// Path is the binary for SourcePath. Use Config.ToolPath to resolve it.
	Path string `mapstructure:"path"`
}

// Tool returns the settings of a tool, such as "clang-tidy".
func (t *Tools) Tool(name string) Tool {
	res := t.ByName[name]
	if res.Source == "" {
		res.Source = SourceManaged
	}

	return res
}

// validate checks what the JSON Schema can't explain well: how "source" and "path" go together.
func (t *Tools) validate() error {
	for _, name := range slices.Sorted(maps.Keys(t.ByName)) {
		tool := t.Tool(name)

		if tool.Source == SourcePath && tool.Path == "" {
			return fmt.Errorf("tools.%s: source %q needs \"path\"", name, SourcePath)
		}

		if tool.Source != SourcePath && tool.Path != "" {
			return fmt.Errorf("tools.%s: \"path\" needs source %q, got %q", name, SourcePath, tool.Source)
		}
	}

	return nil
}
