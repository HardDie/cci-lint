// Package config defines the .cci-lint.yml structure and its loader.
package config

import "path/filepath"

// Version is the only supported value of the top-level "version" key.
const Version = "1"

// Config is the whole configuration file (see ADR 006).
type Config struct {
	Version string `mapstructure:"version"`
	// Presets are bundles of settings under the ones of the file; the loader has already applied them.
	Presets    []string   `mapstructure:"presets"`
	Run        Run        `mapstructure:"run"`
	Linters    Linters    `mapstructure:"linters"`
	Tools      Tools      `mapstructure:"tools"`
	Formatters Formatters `mapstructure:"formatters"`
	Output     Output     `mapstructure:"output"`
	Issues     Issues     `mapstructure:"issues"`
	Severity   Severity   `mapstructure:"severity"`

	// ConfigFile is the absolute path of the loaded file, or "" when defaults are used.
	ConfigFile string `mapstructure:"-"`
}

// NewDefault returns the configuration used when no file is found.
// A loaded file overrides only the keys it sets.
func NewDefault() *Config {
	return &Config{
		Version: Version,
		Run: Run{
			Cache:              true,
			SkipDirsUseDefault: true,
			Headers:            Headers{Language: "c"},
			Macros:             Macros{Sets: []string{"windows"}},
		},
		Linters: Linters{
			Default: GroupStandard,
			Settings: LintersSettings{
				BannedAPI:      BannedAPISettings{UseDefault: true},
				Cognitive:      ComplexitySettings{Max: 30},
				CommentStyle:   CommentStyleSettings{Block: CommentBlockAny, Marks: CommentMarksAny},
				Cyclomatic:     ComplexitySettings{Max: 30},
				Dupl:           DuplSettings{Threshold: 150},
				FloatLiteral:   FloatLiteralSettings{Suffix: true, Digits: true},
				FunctionLength: FunctionLengthSettings{Lines: 80, Statements: 50, IgnoreComments: true},
				HeaderGuard:    HeaderGuardSettings{Style: HeaderGuardAny},
				LocalVars:      LocalVarsSettings{Max: 10},
				MacroStyle:     MacroStyleSettings{DoWhile: true},
				MemberOrder: MemberOrderSettings{
					Access: []string{"public", "protected", "private"}, FriendsFirst: true, Variables: VariablesFirst,
				},
				NestingDepth:     NestingDepthSettings{Max: 5},
				Nolintlint:       NolintlintSettings{Unused: true},
				RecursiveSuffix:  RecursiveSuffixSettings{Suffix: "_r"},
				RepeatedLiterals: RepeatedLiteralsSettings{MinLength: 3, MinOccurrences: 3},
				TodoComments:     TodoCommentsSettings{Keywords: []string{"TODO", "FIXME", "XXX"}},
				TypedefStyle: TypedefStyleSettings{
					Forbid: []string{TypedefStruct, TypedefUnion, TypedefEnum, TypedefPointer},
				},
				Whitespace:          WhitespaceSettings{Trailing: true, FinalNewline: true, BlockEdges: true},
				Yoda:                YodaSettings{Style: YodaNever},
				SwitchCases:         SwitchCasesSettings{Declarations: true, FallThrough: true, Comment: `(?i)fall(s|ing)?[ -]?thr(u|ough)`},
				ConditionComplexity: ConditionComplexitySettings{Max: 3},
				FileLength:          FileLengthSettings{Max: 1000},
				ConditionalCode:     ConditionalCodeSettings{Functions: true, Enums: true},
				DeclarationPlace:    DeclarationPlaceSettings{HeaderBodies: HeaderBodiesInline, SourceExtern: true},
				IncludeOrder: IncludeOrderSettings{
					Order: []string{IncludeLocal, IncludeProject, IncludeSystem}, BlankLines: true,
					ModuleDirs: []string{"src", "source", "inc", "include"},
				},
				SectionOrder: SectionOrderSettings{Order: []string{
					SectionIncludes, SectionConstants, SectionTypes, SectionGlobals, SectionMacros, SectionFunctions,
				}},
				Doxygen:     DoxygenSettings{Functions: DoxygenExtern, Place: DoxygenHeader, Bodies: true},
				GotoCleanup: GotoCleanupSettings{ForwardOnly: true, EarlyExit: true},
				AllocStyle: AllocStyleSettings{NullAfterFree: true, NoCast: true,
					Alloc: []string{"malloc", "calloc", "realloc"}, Free: []string{"free"},
				},
				ZeroInit: ZeroInitSettings{Memset: true},
				SingleExit: SingleExitSettings{Functions: []string{
					"malloc", "calloc", "realloc", "strdup", "strndup",
					"fopen", "fdopen", "freopen", "tmpfile", "popen", "open", "socket", "opendir", "mmap",
				}},
				PointerChecks: PointerChecksSettings{Results: true,
					Alloc: []string{"malloc", "calloc", "realloc", "strdup", "strndup", "fopen"},
				},
				MagicNumbers: MagicNumbersSettings{
					Checks: []string{
						MagicArgument, MagicArray, MagicAssign, MagicCase, MagicCondition, MagicOperation, MagicReturn,
					},
					IgnoreNumbers: []float64{0, 0.5, 1, 2, 3, 4, 10, 100},
				},
				CompilerWarnings:  CompilerWarningsSettings{Flags: []string{"-Wall", "-Wextra"}},
				Cppcheck:          CppcheckSettings{Enable: []string{"warning", "performance", "portability"}},
				IncludeCleaner:    IncludeCleanerSettings{Unused: true, Missing: true},
				LineLength:        LineLengthSettings{Max: 120, TabWidth: 1},
				IntegerTypes:      IntegerTypesSettings{SignedPrefix: "int", UnsignedPrefix: "uint", Suffix: "_t"},
				NamespaceComments: NamespaceCommentsSettings{ShortNamespaceLines: 10, SpacesBeforeComments: 2},
				UseNullptr:        UseNullptrSettings{NullMacros: []string{"NULL"}},
				InternalLinkage:   InternalLinkageSettings{Functions: true, Variables: true, Types: true},
				ThreadUnsafeCalls: ThreadUnsafeCallsSettings{FunctionSet: "any"},
			},
			Exclusions: Exclusions{Generated: GeneratedLax},
		},
		Formatters: Formatters{
			Settings: FormattersSettings{ClangFormat: ClangFormatSettings{Style: "file", FallbackStyle: "none"}},
		},
		Issues:   Issues{MaxPerLinter: 50, MaxSame: 3, UniqByLine: true},
		Severity: Severity{Default: SeverityLinter},
		Tools:    Tools{AutoInstall: true},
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

// PatchPath returns "issues.new-from-patch" resolved against BaseDir, or "" when unset.
func (c *Config) PatchPath(wd string) string {
	return c.resolve(c.Issues.NewFromPatch, wd)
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
