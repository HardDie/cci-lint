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
	require.ErrorContains(t, err, `unknown preset "nope", want one of cert-c, cert-c-recommendations, google`)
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

func TestPresets_Google(t *testing.T) {
	cfg := load(t, ".cci-lint.yml", "version: \"1\"\npresets: [google]\n")

	assert.Equal(t, "c++", cfg.Run.Headers.Language)
	assert.Equal(t, "c++20", cfg.Run.Fallback.CXXStd)
	assert.Equal(t, 80, cfg.Linters.Settings.LineLength.Max)
	assert.Equal(t, HeaderGuardIfndef, cfg.Linters.Settings.HeaderGuard.Style)
	assert.Equal(t, VariablesLast, cfg.Linters.Settings.MemberOrder.Variables)
	assert.False(t, cfg.Linters.Settings.MemberOrder.FriendsFirst)
	assert.False(t, cfg.Linters.Settings.FloatLiteral.Suffix)
	assert.True(t, cfg.Linters.Settings.FloatLiteral.Digits)
	assert.Equal(t, "Google", cfg.Formatters.Settings.ClangFormat.FallbackStyle)
	assert.Equal(t, []string{"windows"}, cfg.Run.Macros.Sets)
}

func TestPresets_LinuxKernel(t *testing.T) {
	cfg := load(t, ".cci-lint.yml", "version: \"1\"\npresets: [linux-kernel]\n")
	settings := cfg.Linters.Settings

	assert.Equal(t, "gnu11", cfg.Run.Fallback.CStd)
	assert.Contains(t, cfg.Run.Macros.Known, "____cacheline_aligned")
	assert.NotContains(t, cfg.Linters.Enable, "checkpatch")
	assert.Equal(t, 80, settings.LineLength.Max)
	assert.Equal(t, 8, settings.LineLength.TabWidth)
	assert.Equal(t, 10, settings.LocalVars.Max)
	assert.Equal(t, 2, settings.NestingDepth.Max)
	assert.Equal(t, 48, settings.FunctionLength.Lines)
	assert.Zero(t, settings.FunctionLength.Statements)
	assert.Equal(t, []string{"struct", "union", "enum", "pointer"}, settings.TypedefStyle.Forbid)
	assert.True(t, settings.MacroStyle.DoWhile)
	assert.Equal(t, "kernel", settings.CommentStyle.Block)
	assert.False(t, settings.Whitespace.BlockEdges)
	assert.True(t, settings.Whitespace.Trailing)

	assert.Empty(t, settings.ClangTidy.Checks)
	assert.Contains(t, cfg.Linters.Enable, "identifier-naming")
	assert.Equal(t, NameStyle{Case: "lower_case", Ignore: "^_+[a-z0-9_]*$"}, settings.IdentifierNaming["function"])
	assert.Equal(t, "UPPER_CASE", settings.IdentifierNaming["macro-definition"].Case)

	assert.Equal(t, "file", cfg.Formatters.Settings.ClangFormat.Style)
	assert.Contains(t, cfg.Formatters.Settings.ClangFormat.FallbackStyle, "BreakBeforeBraces: Linux")
}

func TestPresets_Several(t *testing.T) {
	google := load(t, ".cci-lint.yml", "version: \"1\"\npresets: [idtech, google]\n")
	idtech := load(t, ".cci-lint.yml", "version: \"1\"\npresets: [google, idtech]\n")

	// The later one wins.
	assert.Equal(t, "lower_case", google.Linters.Settings.IdentifierNaming["variable"].Case)
	assert.Equal(t, "camelBack", idtech.Linters.Settings.IdentifierNaming["variable"].Case)
	assert.Equal(t, "Google", google.Formatters.Settings.ClangFormat.FallbackStyle)
	assert.Contains(t, idtech.Formatters.Settings.ClangFormat.FallbackStyle, "UseTab: Always")

	for _, cfg := range []*Config{google, idtech} {
		// Lists add up, and what only one of them sets stays.
		assert.Contains(t, cfg.Linters.Enable, "function-header")
		assert.Contains(t, cfg.Linters.Enable, "header-guard")
		assert.Contains(t, cfg.Linters.Enable, "explicit-constructor")
		assert.Contains(t, cfg.Linters.Enable, "const-method")
		assert.Equal(t, "id", cfg.Linters.Settings.FileName.ClassPrefix)
		assert.Equal(t, 80, cfg.Linters.Settings.LineLength.Max)
		assert.Equal(t, 4, cfg.Linters.Settings.LineLength.TabWidth)
		assert.Equal(t, []string{"windows", "idtech"}, cfg.Run.Macros.Sets)
	}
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

		assert.Equal(t, []string{"-bugprone-*"}, cfg.Linters.Settings.ClangTidy.Checks)
		// The rest of the style stays.
		assert.Equal(t, NameStyle{Case: "lower_case", Prefix: "id"}, cfg.Linters.Settings.IdentifierNaming["class"])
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
    identifier-naming:
      class: {case: lower_case}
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
[linters.settings.identifier-naming.class]
case = "lower_case"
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
