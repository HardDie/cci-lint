package config

// LintersSettings holds "linters.settings": one field per linter that has settings.
type LintersSettings struct {
	BannedAPI        BannedAPISettings        `mapstructure:"banned-api"`
	ClangTidy        ClangTidySettings        `mapstructure:"clang-tidy"`
	Cognitive        ComplexitySettings       `mapstructure:"cognitive"`
	CompilerWarnings CompilerWarningsSettings `mapstructure:"compiler-warnings"`
	Cppcheck         CppcheckSettings         `mapstructure:"cppcheck"`
	Cyclomatic       ComplexitySettings       `mapstructure:"cyclomatic"`
	FileHeader       FileHeaderSettings       `mapstructure:"file-header"`
	FunctionLength   FunctionLengthSettings   `mapstructure:"function-length"`
	HeaderGuard      HeaderGuardSettings      `mapstructure:"header-guard"`
	IncludeCleaner   IncludeCleanerSettings   `mapstructure:"include-cleaner"`
	LineLength       LineLengthSettings       `mapstructure:"line-length"`
	Misspell         MisspellSettings         `mapstructure:"misspell"`
	NestingDepth     NestingDepthSettings     `mapstructure:"nesting-depth"`
	Nolintlint       NolintlintSettings       `mapstructure:"nolintlint"`
	TodoComments     TodoCommentsSettings     `mapstructure:"todo-comments"`
	Whitespace       WhitespaceSettings       `mapstructure:"whitespace"`
}

// BannedAPISettings configures the banned-api linter.
type BannedAPISettings struct {
	// UseDefault adds the built-in list of unsafe C functions to Functions.
	UseDefault bool             `mapstructure:"use-default"`
	Functions  []BannedFunction `mapstructure:"functions"`
	Includes   []BannedInclude  `mapstructure:"includes"`
}

// BannedFunction is a function that must not be called.
type BannedFunction struct {
	// Name is as in the call, such as "gets" or "std::rand".
	Name string `mapstructure:"name"`
	// Message says why, or what to use instead.
	Message string `mapstructure:"message"`
}

// BannedInclude is a header that must not be included.
type BannedInclude struct {
	// Path is a regex on the name in the #include, without its delimiters.
	Path    string `mapstructure:"path"`
	Message string `mapstructure:"message"`
}

// ComplexitySettings configures the cyclomatic and cognitive linters.
type ComplexitySettings struct {
	// Max is the highest allowed complexity of a function.
	Max int `mapstructure:"max"`
}

// FileHeaderSettings configures the file-header linter. Without a template it reports nothing.
type FileHeaderSettings struct {
	// Template is the text of the comment that files start with, without comment marks.
	// {{YEAR}} matches a year or a range of years, {{ANY}} the rest of the line.
	Template string `mapstructure:"template"`
	// TemplatePath is a file with the template, relative to the config's directory.
	TemplatePath string `mapstructure:"template-path"`
}

// FunctionLengthSettings configures the function-length linter; 0 turns a limit off.
type FunctionLengthSettings struct {
	// Lines is the highest number of lines between the braces.
	Lines int `mapstructure:"lines"`
	// Statements is the highest number of statements, nested ones included.
	Statements int `mapstructure:"statements"`
	// IgnoreComments leaves out lines that have only a comment.
	IgnoreComments bool `mapstructure:"ignore-comments"`
}

// Values of HeaderGuardSettings.Style.
const (
	HeaderGuardAny        = "any"
	HeaderGuardIfndef     = "ifndef"
	HeaderGuardPragmaOnce = "pragma-once"
)

// HeaderGuardSettings configures the header-guard linter.
type HeaderGuardSettings struct {
	// Style is HeaderGuardAny, HeaderGuardIfndef or HeaderGuardPragmaOnce.
	Style string `mapstructure:"style"`
}

// MisspellSettings configures the misspell linter.
type MisspellSettings struct {
	// IgnoreWords are misspellings that are fine here; case does not matter.
	IgnoreWords []string `mapstructure:"ignore-words"`
	// ExtraWords are more misspellings.
	ExtraWords []MisspellWord `mapstructure:"extra-words"`
}

// MisspellWord is a misspelling and its correction.
type MisspellWord struct {
	Typo       string `mapstructure:"typo"`
	Correction string `mapstructure:"correction"`
}

// NestingDepthSettings configures the nesting-depth linter.
type NestingDepthSettings struct {
	// Max is the deepest allowed nesting of control statements in a function.
	Max int `mapstructure:"max"`
}

// NolintlintSettings configures the nolintlint linter.
type NolintlintSettings struct {
	// Unused reports directives that suppress nothing.
	Unused bool `mapstructure:"unused"`
	// RequireReason reports directives without "// reason".
	RequireReason bool `mapstructure:"require-reason"`
	// RequireSpecific reports directives without linter names.
	RequireSpecific bool `mapstructure:"require-specific"`
}

// TodoCommentsSettings configures the todo-comments linter.
type TodoCommentsSettings struct {
	// Keywords are looked for at the start of comment lines. In another case than here they count
	// only where they can't be prose, such as "todo:".
	Keywords []string `mapstructure:"keywords"`
}

// WhitespaceSettings configures the whitespace linter.
type WhitespaceSettings struct {
	// Trailing reports spaces and tabs at the end of a line.
	Trailing bool `mapstructure:"trailing"`
	// FinalNewline reports a file that does not end with exactly one line break.
	FinalNewline bool `mapstructure:"final-newline"`
	// BlockEdges reports blank lines after "{" and before "}".
	BlockEdges bool `mapstructure:"block-edges"`
	// MaxBlankLines is the highest number of blank lines in a row; 0 means any number.
	MaxBlankLines int `mapstructure:"max-blank-lines"`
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
