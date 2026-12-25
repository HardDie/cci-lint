package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func load(t *testing.T, name, content string) *Config {
	t.Helper()

	cfg := NewDefault()
	require.NoError(t, LoadFile(writeFile(t, t.TempDir(), name, content), cfg))

	return cfg
}

func TestPresets_Files(t *testing.T) {
	files, err := os.ReadDir("presets")
	require.NoError(t, err)

	var names []string
	for _, f := range files {
		names = append(names, strings.TrimSuffix(f.Name(), ".yml"))
	}

	assert.ElementsMatch(t, Presets, names)

	for _, name := range Presets {
		raw, err := readPreset(name)
		require.NoError(t, err)
		require.NoError(t, Validate(raw), name)
		assert.NotContains(t, raw, "presets")
		require.NoError(t, LoadFile(filepath.Join("presets", name+".yml"), NewDefault()), name)

		// The schema knows the preset.
		load(t, ".cci-lint.yml", "version: \"1\"\npresets: ["+name+"]\n")
	}
}

func TestPresets_Unknown(t *testing.T) {
	err := LoadFile(writeFile(t, t.TempDir(), ".cci-lint.yml", "version: \"1\"\npresets: [nope]\n"), NewDefault())
	require.ErrorContains(t, err, "/presets/0")

	_, err = expandPresets(map[string]any{"presets": []any{"nope"}})
	require.ErrorContains(t, err, `unknown preset "nope", want one of idtech`)
}

func TestPresets_Alone(t *testing.T) {
	cfg := load(t, ".cci-lint.yml", "version: \"1\"\npresets: [idtech]\n")

	assert.Equal(t, []string{"idtech"}, cfg.Presets)
	assert.Contains(t, cfg.Linters.Enable, "function-header")
	assert.NotContains(t, cfg.Linters.Enable, "void-params")
	assert.Equal(t, "id", cfg.Linters.Settings.FileName.ClassPrefix)
	assert.Equal(t, []string{"clang-format"}, cfg.Formatters.Enable)
	assert.Equal(t, "file", cfg.Formatters.Settings.ClangFormat.Style)
	assert.Equal(t, []string{"windows", "idtech"}, cfg.Run.Macros.Sets)
	// Defaults stay where the preset says nothing.
	assert.Equal(t, 120, cfg.Linters.Settings.LineLength.Max)
	assert.Equal(t, GroupStandard, cfg.Linters.Default)
}

func TestPresets_ConfigWins(t *testing.T) {
	want := func(t *testing.T, cfg *Config) {
		t.Helper()

		assert.Contains(t, cfg.Linters.Enable, "void-params")
		assert.Contains(t, cfg.Linters.Enable, "class-header")
		assert.NotContains(t, cfg.Linters.Enable, "function-header")
		assert.Equal(t, []string{"function-header"}, cfg.Linters.Disable)
		assert.Equal(t, "my", cfg.Linters.Settings.FileName.ClassPrefix)
		assert.Equal(t, 4, cfg.Linters.Settings.LineLength.TabWidth)
		assert.Equal(t, 100, cfg.Linters.Settings.LineLength.Max)
		assert.Equal(t, []string{"windows"}, cfg.Run.Macros.Sets)
		assert.Empty(t, cfg.Formatters.Enable)

		tidy := cfg.Linters.Settings.ClangTidy
		assert.Equal(t, "readability-identifier-naming", tidy.Checks[0])
		assert.Equal(t, "-bugprone-*", tidy.Checks[len(tidy.Checks)-1])
		assert.Equal(t, "lower_case", tidy.CheckOptions["readability-identifier-naming.FunctionCase"])
		assert.Equal(t, "id", tidy.CheckOptions["readability-identifier-naming.ClassPrefix"])
		assert.Equal(t, []ExclusionRule{{IssueMatch{Linters: []string{"overloads"}, Path: "^x/"}}}, cfg.Linters.Exclusions.Rules)
	}

	t.Run("yaml", func(t *testing.T) {
		want(t, load(t, ".cci-lint.yml", `
version: "1"
presets: [idtech]
run: {macros: {sets: [windows]}}
linters:
  enable: [void-params]
  disable: [function-header]
  settings:
    file-name: {class-prefix: my}
    line-length: {max: 100}
    clang-tidy:
      checks: [-bugprone-*]
      check-options: {readability-identifier-naming.FunctionCase: lower_case}
  exclusions:
    rules: [{linters: [overloads], path: ^x/}]
formatters: {disable: [clang-format]}
`))
	})

	// TOML has other types for lists of tables.
	t.Run("toml", func(t *testing.T) {
		want(t, load(t, ".cci-lint.toml", `
version = "1"
presets = ["idtech"]
[run.macros]
sets = ["windows"]
[linters]
enable = ["void-params"]
disable = ["function-header"]
[linters.settings.file-name]
class-prefix = "my"
[linters.settings.line-length]
max = 100
[linters.settings.clang-tidy]
checks = ["-bugprone-*"]
[linters.settings.clang-tidy.check-options]
"readability-identifier-naming.FunctionCase" = "lower_case"
[[linters.exclusions.rules]]
linters = ["overloads"]
path = "^x/"
[formatters]
disable = ["clang-format"]
`))
	})
}

func TestOverlay(t *testing.T) {
	first := map[string]any{"linters": map[string]any{"enable": []any{"a", "b"}, "disable": []any{"c"}}}
	second := map[string]any{"linters": map[string]any{"enable": []any{"c"}, "disable": []any{"a"}}}

	assert.Equal(t, map[string]any{"linters": map[string]any{
		"enable": []any{"b", "c"}, "disable": []any{"a"},
	}}, overlay(first, second))

	// A config that contradicts itself stays wrong, so that the registry reports it.
	both := map[string]any{"linters": map[string]any{"enable": []any{"a"}, "disable": []any{"a"}}}
	assert.Equal(t, both, overlay(map[string]any{}, both))

	assert.Equal(t, []any{"a", "b"}, first["linters"].(map[string]any)["enable"], "arguments stay as they are")
}
