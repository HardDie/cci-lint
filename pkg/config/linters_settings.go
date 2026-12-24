package config

// LintersSettings holds "linters.settings": one field per linter that has settings.
type LintersSettings struct {
	ClangTidy        ClangTidySettings        `mapstructure:"clang-tidy"`
	CompilerWarnings CompilerWarningsSettings `mapstructure:"compiler-warnings"`
	Cppcheck         CppcheckSettings         `mapstructure:"cppcheck"`
	IncludeCleaner   IncludeCleanerSettings   `mapstructure:"include-cleaner"`
	LineLength       LineLengthSettings       `mapstructure:"line-length"`
}

// ClangTidySettings configures the clang-tidy linter.
type ClangTidySettings struct {
	// Checks are globs, "-" in front disables. They are added after the ones of the
	// .clang-tidy file, or after the default ones if there is no such file.
	Checks []string `mapstructure:"checks"`
	// ConfigFile replaces the search for .clang-tidy files. It is relative to the config's directory.
	ConfigFile string `mapstructure:"config-file"`
}

// CompilerWarningsSettings configures the compiler-warnings linter.
type CompilerWarningsSettings struct {
	// Compiler is a program name or path that replaces the compiler of every call.
	Compiler string `mapstructure:"compiler"`
	// Flags are added after the flags of the file.
	Flags []string `mapstructure:"flags"`
}

// CppcheckSettings configures the cppcheck linter.
type CppcheckSettings struct {
	// Enable has the --enable groups. Errors are always reported.
	Enable []string `mapstructure:"enable"`
	// Inconclusive also reports what cppcheck is not sure about.
	Inconclusive bool `mapstructure:"inconclusive"`
	// Suppress has message ids that are not reported.
	Suppress []string `mapstructure:"suppress"`
}

// IncludeCleanerSettings configures the include-cleaner linter.
type IncludeCleanerSettings struct {
	// Unused reports includes that nothing in the file needs.
	Unused bool `mapstructure:"unused"`
	// Missing reports headers that the file uses only through other headers.
	Missing bool `mapstructure:"missing"`
	// IgnoreHeaders are regexes on the end of header paths that are not reported.
	IgnoreHeaders []string `mapstructure:"ignore-headers"`
}

// LineLengthSettings configures the line-length linter.
type LineLengthSettings struct {
	// Max is the longest allowed line, in columns.
	Max int `mapstructure:"max"`
	// TabWidth is the column width of a tab stop.
	TabWidth int `mapstructure:"tab-width"`
}
