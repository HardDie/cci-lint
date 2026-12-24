// Package config defines the .cci-lint.yml structure and its loader.
package config

import "path/filepath"

// Version is the only supported value of the top-level "version" key.
const Version = "1"

// Config is the whole configuration file (see ADR 006).
type Config struct {
	Version    string     `mapstructure:"version"`
	Run        Run        `mapstructure:"run"`
	Linters    Linters    `mapstructure:"linters"`
	Tools      Tools      `mapstructure:"tools"`
	Formatters Formatters `mapstructure:"formatters"`
	Output     Output     `mapstructure:"output"`

	// ConfigFile is the absolute path of the loaded file, or "" when defaults are used.
	ConfigFile string `mapstructure:"-"`
}

// NewDefault returns the configuration used when no file is found.
// A loaded file overrides only the keys it sets.
func NewDefault() *Config {
	return &Config{
		Version: Version,
		Run: Run{
			SkipDirsUseDefault: true,
			Headers:            Headers{Language: "c"},
			Macros:             Macros{Sets: []string{"windows"}},
		},
		Linters: Linters{
			Default: GroupStandard,
			Settings: LintersSettings{
				BannedAPI:        BannedAPISettings{UseDefault: true},
				Cognitive:        ComplexitySettings{Max: 30},
				Cyclomatic:       ComplexitySettings{Max: 30},
				FunctionLength:   FunctionLengthSettings{Lines: 80, Statements: 50, IgnoreComments: true},
				HeaderGuard:      HeaderGuardSettings{Style: HeaderGuardAny},
				NestingDepth:     NestingDepthSettings{Max: 5},
				TodoComments:     TodoCommentsSettings{Keywords: []string{"TODO", "FIXME", "XXX"}},
				Whitespace:       WhitespaceSettings{Trailing: true, FinalNewline: true, BlockEdges: true},
				CompilerWarnings: CompilerWarningsSettings{Flags: []string{"-Wall", "-Wextra"}},
				Cppcheck:         CppcheckSettings{Enable: []string{"warning", "performance", "portability"}},
				IncludeCleaner:   IncludeCleanerSettings{Unused: true, Missing: true},
				LineLength:       LineLengthSettings{Max: 120, TabWidth: 1},
			},
			Exclusions: Exclusions{Generated: GeneratedLax},
		},
		Formatters: Formatters{
			Settings: FormattersSettings{ClangFormat: ClangFormatSettings{Style: "file", FallbackStyle: "none"}},
		},
		Tools: Tools{AutoInstall: true},
	}
}

// BaseDir is the directory that paths and path regexes in the config are relative to:
// the config file's directory, or wd when no file is loaded.
func (c *Config) BaseDir(wd string) string {
	if c.ConfigFile == "" {
		return wd
	}

	return filepath.Dir(c.ConfigFile)
}

// CompileCommandsPath returns "run.compile-commands" resolved against BaseDir, or "" when unset.
func (c *Config) CompileCommandsPath(wd string) string {
	return c.resolve(c.Run.CompileCommands, wd)
}

// ToolPath returns "tools.<name>.path" resolved against BaseDir, or "" when unset.
func (c *Config) ToolPath(name, wd string) string {
	return c.resolve(c.Tools.Tool(name).Path, wd)
}

func (c *Config) resolve(path, wd string) string {
	p := filepath.FromSlash(path)
	if p == "" || filepath.IsAbs(p) {
		return p
	}

	return filepath.Join(c.BaseDir(wd), p)
}
