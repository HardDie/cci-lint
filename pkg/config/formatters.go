package config

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
)

// Names of the built-in formatters.
const (
	FormatterClangFormat = "clang-format"
	FormatterLayout      = "layout"
)

// Formatters holds the "formatters" section. An enabled formatter is run by "fmt",
// and "run" reports the files that it would change.
type Formatters struct {
	Enable []string `mapstructure:"enable"`
	// Disable removes from Enable, for formatters that a preset enables.
	Disable  []string           `mapstructure:"disable"`
	Settings FormattersSettings `mapstructure:"settings"`
}

// FormattersSettings holds "formatters.settings": one field per formatter that has settings.
type FormattersSettings struct {
	ClangFormat ClangFormatSettings `mapstructure:"clang-format"`
	Layout      LayoutSettings      `mapstructure:"layout"`
}

// ClangFormatSettings configures the clang-format formatter.
type ClangFormatSettings struct {
	// Style is "file", which means the nearest .clang-format, or a predefined style, or "{key: value, ...}".
	Style string `mapstructure:"style"`
	// FallbackStyle is used when Style is "file" and there is no .clang-format: a predefined
	// style, "{key: value, ...}", or "none", which leaves the file as it is.
	FallbackStyle string `mapstructure:"fallback-style"`
}

// What may stay on one line: items of LayoutSettings.ShortForms.
const (
	ShortFunctions       = "functions"
	ShortInlineFunctions = "inline-functions"
	ShortIfs             = "ifs"
	ShortLoops           = "loops"
	ShortBlocks          = "blocks"
	ShortEnums           = "enums"
	ShortCaseLabels      = "case-labels"
)

// LayoutSettings configures the layout formatter (see ADR 021). A nil value means the one of Base.
type LayoutSettings struct {
	// Base is a predefined style of clang-format in lower case; "" means llvm.
	Base string `mapstructure:"base"`
	// PreferClangFormatFile lets the nearest .clang-format win over all the rest.
	PreferClangFormatFile bool `mapstructure:"prefer-clang-format-file"`
	// MaxLineLength is in columns; 0 means no limit.
	MaxLineLength *int `mapstructure:"max-line-length"`
	Indent        *int `mapstructure:"indent"`
	// ContinuationIndent and TabWidth are the same as Indent if only that is set.
	ContinuationIndent *int `mapstructure:"continuation-indent"`
	TabWidth           *int `mapstructure:"tab-width"`
	// Tabs is "never" or "always".
	Tabs string `mapstructure:"tabs"`
	// Braces is a value of BreakBeforeBraces in lower case.
	Braces       string `mapstructure:"braces"`
	InsertBraces *bool  `mapstructure:"insert-braces"`
	IndentCase   *bool  `mapstructure:"indent-case"`
	// LabelIndent is the number of spaces before the labels of goto.
	LabelIndent *int `mapstructure:"label-indent"`
	// ShortForms is what may stay on one line. Empty means nothing, nil means as in Base.
	ShortForms *[]string `mapstructure:"short-forms"`
	// Qualifiers is "left", "right" or "leave".
	Qualifiers string `mapstructure:"qualifiers"`
	// Pointers is "left" or "right".
	Pointers      string         `mapstructure:"pointers"`
	SortIncludes  *bool          `mapstructure:"sort-includes"`
	IncludeGroups []IncludeGroup `mapstructure:"include-groups"`
	MaxEmptyLines *int           `mapstructure:"max-empty-lines"`
	// ClangFormat has other options of clang-format, by their names there.
	ClangFormat map[string]any `mapstructure:"clang-format"`
}

// IncludeGroup puts headers into a group. The first one that matches counts.
type IncludeGroup struct {
	// Match is a POSIX regex on the name with its quotes or <>.
	Match string `mapstructure:"match"`
	// Group is the place of the group, from the top of the file.
	Group int `mapstructure:"group"`
}

// LayoutOptions has the options of clang-format that keys of the layout formatter set.
var LayoutOptions = map[string]string{
	"BasedOnStyle":                        "base",
	"ColumnLimit":                         "max-line-length",
	"IndentWidth":                         "indent",
	"ContinuationIndentWidth":             "continuation-indent",
	"TabWidth":                            "tab-width",
	"UseTab":                              "tabs",
	"BreakBeforeBraces":                   "braces",
	"InsertBraces":                        "insert-braces",
	"IndentCaseLabels":                    "indent-case",
	"IndentGotoLabels":                    "label-indent",
	"AllowShortFunctionsOnASingleLine":    "short-forms",
	"AllowShortIfStatementsOnASingleLine": "short-forms",
	"AllowShortLoopsOnASingleLine":        "short-forms",
	"AllowShortBlocksOnASingleLine":       "short-forms",
	"AllowShortEnumsOnASingleLine":        "short-forms",
	"AllowShortCaseLabelsOnASingleLine":   "short-forms",
	"QualifierAlignment":                  "qualifiers",
	"PointerAlignment":                    "pointers",
	"DerivePointerAlignment":              "pointers",
	"SortIncludes":                        "sort-includes",
	"IncludeCategories":                   "include-groups",
	"IncludeBlocks":                       "include-groups",
	"MaxEmptyLinesToKeep":                 "max-empty-lines",
}

// Validate finds settings that contradict each other. "-E" may add formatters after the config was read.
func (f *Formatters) Validate() error {
	for _, option := range slices.Sorted(maps.Keys(f.Settings.Layout.ClangFormat)) {
		if key := LayoutOptions[option]; key != "" {
			return fmt.Errorf("formatters.settings.layout.clang-format: use the key %q of layout instead of %s", key, option)
		}
	}

	if !slices.Contains(f.Enable, FormatterLayout) || slices.Contains(f.Disable, FormatterLayout) {
		return nil
	}

	// Presets had clang-format before layout: what was written for it must not get lost in silence.
	switch {
	case slices.Contains(f.Disable, FormatterClangFormat):
		if slices.Contains(f.Enable, FormatterClangFormat) {
			return nil // the registry reports it
		}

		return errors.New("formatters.disable names clang-format, but the formatter in use is layout: disable that one")
	case slices.Contains(f.Enable, FormatterClangFormat):
		return errors.New("the formatters layout and clang-format are both enabled: " +
			"add the one that you don't want to formatters.disable; presets enable layout")
	case !reflect.DeepEqual(f.Settings.ClangFormat, NewDefault().Formatters.Settings.ClangFormat):
		return errors.New("formatters.settings has clang-format, but the formatter in use is layout: " +
			"use its settings, or disable layout and enable clang-format")
	}

	return nil
}

// shareLayout gives linters the values of the layout formatter that raw does not set for them.
func (c *Config) shareLayout(raw map[string]any) {
	var (
		layout   = &c.Formatters.Settings.Layout
		settings = &c.Linters.Settings
	)

	isSet := func(linter, key string) bool {
		m := raw
		for _, k := range []string{"linters", "settings", linter} {
			m, _ = m[k].(map[string]any)
		}

		_, ok := m[key]

		return ok
	}

	if n := layout.MaxLineLength; n != nil && *n > 0 && !isSet("line-length", "max") {
		settings.LineLength.Max = *n
	}

	if n := layout.TabColumns(); n != nil && !isSet("line-length", "tab-width") {
		settings.LineLength.TabWidth = *n
	}

	if n := layout.LabelIndent; n != nil && !isSet("label-indent", "spaces") {
		settings.LabelIndent.Spaces = *n
	}
}

// TabColumns returns the width of a tab stop, or nil if no key says it.
func (l *LayoutSettings) TabColumns() *int {
	if l.TabWidth != nil {
		return l.TabWidth
	}

	return l.Indent
}
