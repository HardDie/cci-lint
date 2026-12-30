package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLayout_Shared(t *testing.T) {
	const layout = "version: \"1\"\nformatters: {settings: {layout: {max-line-length: 90, indent: 3, label-indent: 1}}}\n"

	settings := load(t, ".cci-lint.yml", layout).Linters.Settings
	assert.Equal(t, LineLengthSettings{Max: 90, TabWidth: 3}, settings.LineLength)
	assert.Equal(t, 1, settings.LabelIndent.Spaces)

	settings = load(t, ".cci-lint.yml", layout+
		"linters: {settings: {line-length: {max: 70, tab-width: 8}, label-indent: {spaces: 0}}}\n").Linters.Settings
	assert.Equal(t, LineLengthSettings{Max: 70, TabWidth: 8}, settings.LineLength)
	assert.Zero(t, settings.LabelIndent.Spaces)

	// No limit for the formatter is none of the linter's business.
	settings = load(t, ".cci-lint.yml", "version: \"1\"\nformatters: {settings: {layout: {max-line-length: 0}}}\n").Linters.Settings
	assert.Equal(t, 120, settings.LineLength.Max)

	// The limit of a preset stays without its formatter.
	settings = load(t, ".cci-lint.yml", "version: \"1\"\npresets: [linux-kernel]\nformatters: {disable: [layout]}\n").Linters.Settings
	assert.Equal(t, LineLengthSettings{Max: 80, TabWidth: 8}, settings.LineLength)
}

func TestLayout_OverPreset(t *testing.T) {
	const preset = "version: \"1\"\npresets: [idtech]\nformatters: {settings: {layout: "

	got := load(t, ".cci-lint.yml", preset+"{indent: 2, clang-format: {ReflowComments: Always}}}}\n").Formatters.Settings.Layout
	assert.Equal(t, 2, *got.Indent)
	assert.Equal(t, "always", got.Tabs)
	assert.True(t, got.PreferClangFormatFile)
	assert.Equal(t, "Always", got.ClangFormat["ReflowComments"])
	assert.Equal(t, -4, got.ClangFormat["AccessModifierOffset"])

	got = load(t, ".cci-lint.yml", preset+"{base: gnu, indent: 2}}}\n").Formatters.Settings.Layout
	assert.Equal(t, LayoutSettings{Base: "gnu", Indent: got.Indent}, got)
}

func TestLayout_Errors(t *testing.T) {
	const version = "version: \"1\"\n"

	for name, tt := range map[string]struct{ config, err string }{
		"option with a key": {"formatters: {settings: {layout: {clang-format: {ColumnLimit: 80}}}}\n",
			`use the key "max-line-length" of layout instead of ColumnLimit`},
		"both":              {"formatters: {enable: [layout, clang-format]}\n", "both enabled"},
		"both, by a preset": {"presets: [google]\nformatters: {enable: [clang-format]}\n", "both enabled"},
		"old disable":       {"presets: [google]\nformatters: {disable: [clang-format]}\n", "disable that one"},
		"old settings": {"presets: [google]\nformatters: {settings: {clang-format: {fallback-style: LLVM}}}\n",
			"the formatter in use is layout"},
		"unknown key":   {"formatters: {settings: {layout: {ident: 4}}}\n", "ident"},
		"unknown value": {"formatters: {settings: {layout: {braces: Linux}}}\n", "braces"},
	} {
		t.Run(name, func(t *testing.T) {
			err := LoadFile(writeFile(t, t.TempDir(), ".cci-lint.yml", version+tt.config), NewDefault())
			require.ErrorContains(t, err, tt.err)
		})
	}

	load(t, ".cci-lint.yml", version+"presets: [google]\nformatters: {enable: [clang-format], disable: [layout]}\n")
	load(t, ".cci-lint.yml", version+"presets: [google]\nformatters: {disable: [clang-format, layout]}\n")
}
