package config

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
}

// ClangFormatSettings configures the clang-format formatter.
type ClangFormatSettings struct {
	// Style is "file", which means the nearest .clang-format, or a predefined style, or "{key: value, ...}".
	Style string `mapstructure:"style"`
	// FallbackStyle is used when Style is "file" and there is no .clang-format: a predefined
	// style, "{key: value, ...}", or "none", which leaves the file as it is.
	FallbackStyle string `mapstructure:"fallback-style"`
}
