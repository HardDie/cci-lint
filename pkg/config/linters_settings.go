package config

// LintersSettings holds "linters.settings": one field per linter that has settings.
type LintersSettings struct {
	AllocStyle          AllocStyleSettings          `mapstructure:"alloc-style"`
	ASCIINames          ASCIINamesSettings          `mapstructure:"ascii-names"`
	BannedAPI           BannedAPISettings           `mapstructure:"banned-api"`
	Braces              BracesSettings              `mapstructure:"braces"`
	Checkpatch          CheckpatchSettings          `mapstructure:"checkpatch"`
	ClangTidy           ClangTidySettings           `mapstructure:"clang-tidy"`
	Cognitive           ComplexitySettings          `mapstructure:"cognitive"`
	CommentStyle        CommentStyleSettings        `mapstructure:"comment-style"`
	CommentedCode       CommentedCodeSettings       `mapstructure:"commented-code"`
	CompilerWarnings    CompilerWarningsSettings    `mapstructure:"compiler-warnings"`
	ConditionComplexity ConditionComplexitySettings `mapstructure:"condition-complexity"`
	ConditionalCode     ConditionalCodeSettings     `mapstructure:"conditional-code"`
	ConstCast           ConstCastSettings           `mapstructure:"const-cast"`
	ConstParameter      ConstParameterSettings      `mapstructure:"const-parameter"`
	Cppcheck            CppcheckSettings            `mapstructure:"cppcheck"`
	Cyclomatic          ComplexitySettings          `mapstructure:"cyclomatic"`
	DeclarationPlace    DeclarationPlaceSettings    `mapstructure:"declaration-place"`
	Doxygen             DoxygenSettings             `mapstructure:"doxygen"`
	Dupl                DuplSettings                `mapstructure:"dupl"`
	FileHeader          FileHeaderSettings          `mapstructure:"file-header"`
	FileLength          FileLengthSettings          `mapstructure:"file-length"`
	FileName            FileNameSettings            `mapstructure:"file-name"`
	FloatLiteral        FloatLiteralSettings        `mapstructure:"float-literal"`
	FunctionHeader      FunctionHeaderSettings      `mapstructure:"function-header"`
	FunctionLength      FunctionLengthSettings      `mapstructure:"function-length"`
	GlobalVars          GlobalVarsSettings          `mapstructure:"global-vars"`
	GotoCleanup         GotoCleanupSettings         `mapstructure:"goto-cleanup"`
	HeaderGuard         HeaderGuardSettings         `mapstructure:"header-guard"`
	IdentifierNaming    map[string]NameStyle        `mapstructure:"identifier-naming"`
	IncludeCleaner      IncludeCleanerSettings      `mapstructure:"include-cleaner"`
	IncludeCycle        IncludeCycleSettings        `mapstructure:"include-cycle"`
	IncludeOrder        IncludeOrderSettings        `mapstructure:"include-order"`
	IncludeStyle        IncludeStyleSettings        `mapstructure:"include-style"`
	IntegerTypes        IntegerTypesSettings        `mapstructure:"integer-types"`
	InternalLinkage     InternalLinkageSettings     `mapstructure:"internal-linkage"`
	LabelIndent         LabelIndentSettings         `mapstructure:"label-indent"`
	LineLength          LineLengthSettings          `mapstructure:"line-length"`
	LocalVars           LocalVarsSettings           `mapstructure:"local-vars"`
	MacroStyle          MacroStyleSettings          `mapstructure:"macro-style"`
	MagicNumbers        MagicNumbersSettings        `mapstructure:"magic-numbers"`
	MemberOrder         MemberOrderSettings         `mapstructure:"member-order"`
	Misspell            MisspellSettings            `mapstructure:"misspell"`
	NamespaceComments   NamespaceCommentsSettings   `mapstructure:"namespace-comments"`
	NestingDepth        NestingDepthSettings        `mapstructure:"nesting-depth"`
	Nolintlint          NolintlintSettings          `mapstructure:"nolintlint"`
	PointerChecks       PointerChecksSettings       `mapstructure:"pointer-checks"`
	RecursiveSuffix     RecursiveSuffixSettings     `mapstructure:"recursive-suffix"`
	RepeatedLiterals    RepeatedLiteralsSettings    `mapstructure:"repeated-literals"`
	RepeatedWords       RepeatedWordsSettings       `mapstructure:"repeated-words"`
	ReservedNames       ReservedNamesSettings       `mapstructure:"reserved-names"`
	SectionOrder        SectionOrderSettings        `mapstructure:"section-order"`
	SingleExit          SingleExitSettings          `mapstructure:"single-exit"`
	SwitchCases         SwitchCasesSettings         `mapstructure:"switch-cases"`
	ThreadUnsafeCalls   ThreadUnsafeCallsSettings   `mapstructure:"thread-unsafe-calls"`
	TodoComments        TodoCommentsSettings        `mapstructure:"todo-comments"`
	TypedefStyle        TypedefStyleSettings        `mapstructure:"typedef-style"`
	UnusedResult        UnusedResultSettings        `mapstructure:"unused-result"`
	UnusedValue         UnusedValueSettings         `mapstructure:"unused-value"`
	UseNullptr          UseNullptrSettings          `mapstructure:"use-nullptr"`
	UseOverride         UseOverrideSettings         `mapstructure:"use-override"`
	Whitespace          WhitespaceSettings          `mapstructure:"whitespace"`
	Yoda                YodaSettings                `mapstructure:"yoda"`
	ZeroInit            ZeroInitSettings            `mapstructure:"zero-init"`
}

// BannedAPISettings configures the banned-api linter.
type BannedAPISettings struct {
	// UseDefault adds the built-in list of unsafe C functions to Functions.
	UseDefault  bool               `mapstructure:"use-default"`
	Functions   []BannedFunction   `mapstructure:"functions"`
	Includes    []BannedInclude    `mapstructure:"includes"`
	Identifiers []BannedIdentifier `mapstructure:"identifiers"`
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

// DuplSettings configures the dupl linter.
type DuplSettings struct {
	// Threshold is the lowest number of tokens in a duplicate.
	Threshold int `mapstructure:"threshold"`
}

// FileHeaderSettings configures the file-header linter. Without a template it reports nothing.
type FileHeaderSettings struct {
	// Template is the text of the comment that files start with, without comment marks.
	// {{YEAR}} matches a year or a range of years, {{ANY}} the rest of the line.
	Template string `mapstructure:"template"`
	// TemplatePath is a file with the template, relative to the config's directory.
	TemplatePath string `mapstructure:"template-path"`
}

// FileNameSettings configures the file-name linter.
type FileNameSettings struct {
	// ClassPrefix is the start of class names that file names leave out, such as "id".
	ClassPrefix string `mapstructure:"class-prefix"`
	// IgnoreCase accepts "winding.h" for Winding.
	IgnoreCase bool `mapstructure:"ignore-case"`
	// Pattern is a regex for the names of all files, with the extension; "" allows any name.
	Pattern string `mapstructure:"pattern"`
}

// Values of CommentStyleSettings.Block.
const (
	CommentBlockAny    = "any"
	CommentBlockKernel = "kernel"
)

// CommentStyleSettings configures the comment-style linter.
type CommentStyleSettings struct {
	// Block is the form of comments of several lines: CommentBlockAny or CommentBlockKernel.
	Block string `mapstructure:"block"`
	// Marks are the allowed comment marks: CommentMarksAny, CommentMarksLine,
	// CommentMarksBlock or CommentMarksByLength.
	Marks string `mapstructure:"marks"`
	// Scripts are the Unicode scripts that letters in comments may be from, such as "Latin";
	// empty allows all.
	Scripts []string `mapstructure:"scripts"`
}

// FloatLiteralSettings configures the float-literal linter.
type FloatLiteralSettings struct {
	// Suffix reports floating-point literals without a suffix: they are double.
	Suffix bool `mapstructure:"suffix"`
	// Digits reports a point without a digit on each side, such as "1.f" and ".5f".
	Digits bool `mapstructure:"digits"`
}

// FunctionHeaderSettings configures the function-header linter.
type FunctionHeaderSettings struct {
	// MinLines is the lowest number of lines between the braces for which a header is needed.
	MinLines int `mapstructure:"min-lines"`
}

// FunctionLengthSettings configures the function-length linter; 0 turns a limit off.
type FunctionLengthSettings struct {
	// Lines is the highest number of lines between the braces.
	Lines int `mapstructure:"lines"`
	// Statements is the highest number of statements, nested ones included.
	Statements int `mapstructure:"statements"`
	// IgnoreComments leaves out lines that have only a comment.
	IgnoreComments bool `mapstructure:"ignore-comments"`
	// Loops is the highest number of loops, nested ones included.
	Loops int `mapstructure:"loops"`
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
	// Name is the name of an #ifndef guard; "" allows any name. {{PATH}} is the path of the header
	// relative to the config's directory and {{FILE}} its last part, in upper case with "_".
	Name string `mapstructure:"name"`
	// Roots are directories, relative to the config's directory, that {{PATH}} leaves out.
	Roots []string `mapstructure:"roots"`
}

// LocalVarsSettings configures the local-vars linter.
type LocalVarsSettings struct {
	// Max is the highest number of local variables in a function.
	Max int `mapstructure:"max"`
}

// MacroStyleSettings configures the macro-style linter.
type MacroStyleSettings struct {
	// DoWhile wants do { ... } while (0) around several statements.
	DoWhile bool `mapstructure:"do-while"`
	// Parentheses wants them around parameters and around a replacement that is an expression.
	Parentheses bool `mapstructure:"parentheses"`
	// Arguments reports calls, assignments, ++ and -- in arguments of macros.
	Arguments bool `mapstructure:"arguments"`
	// UnknownNames reports names in a macro that are neither its parameters nor known in the file.
	UnknownNames bool `mapstructure:"unknown-names"`
	// Constants reports macros that stand for a number or a string.
	Constants bool `mapstructure:"constants"`
	// Functions reports macros with parameters that could be functions.
	Functions bool `mapstructure:"functions"`
	// IgnoreFunctions are regexes on the names of macros that Functions does not report.
	IgnoreFunctions []string `mapstructure:"ignore-functions"`
}

// Values of MemberOrderSettings.Variables.
const (
	VariablesFirst = "first"
	VariablesLast  = "last"
	VariablesAny   = "any"
)

// MemberOrderSettings configures the member-order linter.
type MemberOrderSettings struct {
	// Access is the order of the access levels; one that is not named may stand anywhere.
	Access []string `mapstructure:"access"`
	// FriendsFirst wants friends before all other members.
	FriendsFirst bool `mapstructure:"friends-first"`
	// Variables is where variables stand in an access level, compared to the methods:
	// VariablesFirst, VariablesLast or VariablesAny.
	Variables string `mapstructure:"variables"`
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

// RecursiveSuffixSettings configures the recursive-suffix linter.
type RecursiveSuffixSettings struct {
	// Suffix is the end of the names of recursive functions.
	Suffix string `mapstructure:"suffix"`
}

// RepeatedLiteralsSettings configures the repeated-literals linter.
type RepeatedLiteralsSettings struct {
	// MinLength is the lowest number of characters in a string that counts.
	MinLength int `mapstructure:"min-length"`
	// MinOccurrences is the lowest number of uses in one file that is reported.
	MinOccurrences int `mapstructure:"min-occurrences"`
	// Ignore are regexes on the content of literals that are not reported.
	Ignore []string `mapstructure:"ignore"`
	// Numbers also reports numbers, except trivial ones such as 0 and 1.
	Numbers bool `mapstructure:"numbers"`
}

// TodoCommentsSettings configures the todo-comments linter.
type TodoCommentsSettings struct {
	// Keywords are looked for at the start of comment lines. In another case than here they count
	// only where they can't be prose, such as "todo:".
	Keywords []string `mapstructure:"keywords"`
}

// Values of TypedefStyleSettings.Forbid.
const (
	TypedefStruct  = "struct" // also a class
	TypedefUnion   = "union"
	TypedefEnum    = "enum"
	TypedefPointer = "pointer"
)

// TypedefStyleSettings configures the typedef-style linter.
type TypedefStyleSettings struct {
	// Forbid has what a typedef must not hide: TypedefStruct, TypedefUnion, TypedefEnum, TypedefPointer.
	Forbid []string `mapstructure:"forbid"`
	// Require has the types that need a typedef: TypedefStruct, TypedefUnion, TypedefEnum.
	Require []string `mapstructure:"require"`
	// SameName wants the tag and the typedef to have the same name.
	SameName bool `mapstructure:"same-name"`
	// NoKeyword reports "struct foo x" where the file has a typedef for struct foo.
	NoKeyword bool `mapstructure:"no-keyword"`
	// Keyword is the opposite: it reports "foo x" where the file has a typedef for struct foo.
	Keyword bool `mapstructure:"keyword"`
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

// CheckpatchSettings configures the checkpatch linter.
type CheckpatchSettings struct {
	// Path is the script, relative to the config's directory. Without it, it is scripts/checkpatch.pl
	// there or above it up to the git root, or checkpatch.pl on PATH.
	Path string `mapstructure:"path"`
	// Types are the only message types to report, such as "SPACING". Ignore has no effect then.
	Types []string `mapstructure:"types"`
	// Ignore has message types that are not reported.
	Ignore []string `mapstructure:"ignore"`
	// Strict also reports the messages of the level CHECK.
	Strict bool `mapstructure:"strict"`
	// MaxLineLength needs Strict; 0 means the default of the script.
	MaxLineLength int `mapstructure:"max-line-length"`
}

// ClangTidySettings configures the clang-tidy linter.
type ClangTidySettings struct {
	// Checks are globs, "-" in front disables. They are added after the ones of the
	// .clang-tidy file, or after the default ones if there is no such file.
	Checks []string `mapstructure:"checks"`
	// ConfigFile replaces the search for .clang-tidy files. It is relative to the config's directory.
	ConfigFile string `mapstructure:"config-file"`
	// CheckOptions are "check.Option: value", a string, number or boolean. They win over the ones of the .clang-tidy file.
	CheckOptions map[string]any `mapstructure:"check-options"`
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
	// Misra configures the check of C files against MISRA C:2012.
	Misra CppcheckMisra `mapstructure:"misra"`
}

// CppcheckMisra holds the "misra" section of the cppcheck linter.
type CppcheckMisra struct {
	// Enable runs the MISRA addon of cppcheck, which needs Python.
	Enable bool `mapstructure:"enable"`
	// RuleTexts is a file with the texts of the rules, relative to Config.BaseDir; "" shows only their numbers.
	RuleTexts string `mapstructure:"rule-texts"`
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

// BannedIdentifier is a pattern of names that must not be used: types, macros, functions or variables.
type BannedIdentifier struct {
	// Pattern is a regex on the whole or a part of the name.
	Pattern string `mapstructure:"pattern"`
	Message string `mapstructure:"message"`
}

// Values of YodaSettings.Style.
const (
	YodaNever  = "never"
	YodaAlways = "always"
)

// YodaSettings configures the yoda linter.
type YodaSettings struct {
	// Style is where the constant stands: YodaNever wants it on the right, YodaAlways on the left.
	Style string `mapstructure:"style"`
}

// SwitchCasesSettings configures the switch-cases linter.
type SwitchCasesSettings struct {
	// Declarations reports code before the first case: its initializers never run.
	Declarations bool `mapstructure:"declarations"`
	// FallThrough reports a case that goes on into the next one without a comment or an attribute.
	FallThrough bool `mapstructure:"fall-through"`
	// Comment is a regex for the comments that allow it.
	Comment string `mapstructure:"comment"`
}

// ConditionComplexitySettings configures the condition-complexity linter.
type ConditionComplexitySettings struct {
	// Max is the highest number of && and || in a condition.
	Max int `mapstructure:"max"`
}

// Values of IncludeOrderSettings.Order.
const (
	IncludeLocal   = "local"
	IncludeProject = "project"
	IncludeSystem  = "system"
)

// IncludeOrderSettings configures the include-order linter.
type IncludeOrderSettings struct {
	// Order has the groups of headers from the top; one that is not named may stand anywhere.
	Order []string `mapstructure:"order"`
	// Project are regexes on the names of project headers, without delimiters. They need <>.
	Project []string `mapstructure:"project"`
	// Local are regexes on the names of local headers. They need quotes and win over Project.
	Local []string `mapstructure:"local"`
	// Detect looks for the header next to the file and in its module to tell local headers from project ones.
	Detect bool `mapstructure:"detect"`
	// ModuleDirs are names of directories that make one module if they are in the same directory.
	// Detect takes the headers of the whole module for local ones.
	ModuleDirs []string `mapstructure:"module-dirs"`
	// BlankLines wants a blank line between two groups.
	BlankLines bool `mapstructure:"blank-lines"`
	// Overrides change the settings per path. All matches apply in order.
	Overrides []IncludeOrderOverride `mapstructure:"overrides"`
}

// IncludeOrderOverride replaces settings of the files whose path matches the regex Path.
// Nil means that the setting stays; an empty list replaces it.
type IncludeOrderOverride struct {
	Path       string   `mapstructure:"path"`
	Order      []string `mapstructure:"order"`
	Project    []string `mapstructure:"project"`
	Local      []string `mapstructure:"local"`
	Detect     *bool    `mapstructure:"detect"`
	ModuleDirs []string `mapstructure:"module-dirs"`
	BlankLines *bool    `mapstructure:"blank-lines"`
}

// IncludeStyleSettings configures the include-style linter.
type IncludeStyleSettings struct {
	// Headers are more headers that need <>, besides those of the C and C++ standards.
	Headers []string `mapstructure:"headers"`
}

// LabelIndentSettings configures the label-indent linter.
type LabelIndentSettings struct {
	// Spaces is the number of spaces before a label.
	Spaces int `mapstructure:"spaces"`
}

// FileLengthSettings configures the file-length linter.
type FileLengthSettings struct {
	// Max is the highest number of lines in a file.
	Max int `mapstructure:"max"`
}

// ConditionalCodeSettings configures the conditional-code linter.
type ConditionalCodeSettings struct {
	// Functions reports #if, #ifdef and #ifndef in function bodies.
	Functions bool `mapstructure:"functions"`
	// Enums reports them in the lists of enums.
	Enums bool `mapstructure:"enums"`
}

// Values of CommentStyleSettings.Marks.
const (
	CommentMarksAny   = "any"
	CommentMarksLine  = "line"
	CommentMarksBlock = "block"
	// CommentMarksByLength is "//" for one line and "/* */" for several.
	CommentMarksByLength = "by-length"
)

// Values of DeclarationPlaceSettings.HeaderBodies.
const (
	HeaderBodiesAny    = "any"
	HeaderBodiesInline = "inline"
	HeaderBodiesNever  = "never"
)

// DeclarationPlaceSettings configures the declaration-place linter.
type DeclarationPlaceSettings struct {
	// HeaderBodies is which functions may have a body in a header: HeaderBodiesAny,
	// HeaderBodiesInline or HeaderBodiesNever.
	HeaderBodies string `mapstructure:"header-bodies"`
	// StaticInline reports inline functions with a body in a C header that are not static.
	StaticInline bool `mapstructure:"static-inline"`
	// SourceExtern reports functions that a source declares with extern.
	SourceExtern bool `mapstructure:"source-extern"`
	// MainFile is a regex for the name of the file with main(); "" allows any name.
	MainFile string `mapstructure:"main-file"`
}

// Values of SectionOrderSettings.Order.
const (
	SectionIncludes   = "includes"
	SectionConstants  = "constants" // macros without parameters
	SectionTypes      = "types"
	SectionGlobals    = "globals"
	SectionMacros     = "macros" // with parameters
	SectionPrototypes = "prototypes"
	SectionFunctions  = "functions"
)

// SectionOrderSettings configures the section-order linter.
type SectionOrderSettings struct {
	// Order has the sections from the top of a file to its end; one that is not named may stand anywhere.
	Order []string `mapstructure:"order"`
}

// Values of DoxygenSettings.Functions.
const (
	DoxygenAll    = "all"
	DoxygenExtern = "extern"
	DoxygenNone   = "none"
)

// Values of DoxygenSettings.Place.
const (
	DoxygenHeader = "header"
	DoxygenSource = "source"
	DoxygenAny    = "any"
)

// DoxygenSettings configures the doxygen linter.
type DoxygenSettings struct {
	// Functions is which functions need a comment: DoxygenAll, DoxygenExtern or DoxygenNone.
	Functions string `mapstructure:"functions"`
	// Place is where the comment of a function that is not static stands: DoxygenHeader at the
	// declaration in the header, DoxygenSource at the definition, or DoxygenAny.
	Place string `mapstructure:"place"`
	// Bodies reports Doxygen comments in function bodies.
	Bodies bool `mapstructure:"bodies"`
}

// GotoCleanupSettings configures the goto-cleanup linter.
type GotoCleanupSettings struct {
	// Labels are regexes for the allowed labels; empty allows all.
	Labels []string `mapstructure:"labels"`
	// ForwardOnly reports jumps back.
	ForwardOnly bool `mapstructure:"forward-only"`
	// EarlyExit reports a return in the cleanup before its end.
	EarlyExit bool `mapstructure:"early-exit"`
}

// AllocStyleSettings configures the alloc-style linter.
type AllocStyleSettings struct {
	// NullAfterFree wants the pointer to be set right after it is freed.
	NullAfterFree bool `mapstructure:"null-after-free"`
	// NoCast reports casts of allocated memory in C.
	NoCast bool `mapstructure:"no-cast"`
	// Alloc and Free have the names of the functions.
	Alloc []string `mapstructure:"alloc"`
	Free  []string `mapstructure:"free"`
}

// ZeroInitSettings configures the zero-init linter.
type ZeroInitSettings struct {
	// Memset reports memset(&x, 0, sizeof(x)) right after the declaration of x.
	Memset bool `mapstructure:"memset"`
	// Uninitialized reports local arrays and structs without an initializer.
	Uninitialized bool `mapstructure:"uninitialized"`
}

// SingleExitSettings configures the single-exit linter.
type SingleExitSettings struct {
	// Functions have the names of functions whose result must be released.
	Functions []string `mapstructure:"functions"`
}

// PointerChecksSettings configures the pointer-checks linter.
type PointerChecksSettings struct {
	// Parameters checks the parameters of functions.
	Parameters bool `mapstructure:"parameters"`
	// Results checks variables that are set from the functions in Alloc.
	Results bool `mapstructure:"results"`
	// Alloc has the names of functions that may return NULL.
	Alloc []string `mapstructure:"alloc"`
	// IgnoreFunctions are regexes for the names of functions that are not checked.
	IgnoreFunctions []string `mapstructure:"ignore-functions"`
}

// CommentedCodeSettings configures the commented-code linter.
type CommentedCodeSettings struct {
	// WholeFile also looks outside of function bodies, and for directives such as #define.
	WholeFile bool `mapstructure:"whole-file"`
}

// ASCIINamesSettings configures the ascii-names linter.
type ASCIINamesSettings struct {
	// Strings also reports string and character literals.
	Strings bool `mapstructure:"strings"`
}

// RepeatedWordsSettings configures the repeated-words linter.
type RepeatedWordsSettings struct {
	// IgnoreWords are more words that may be repeated; case does not matter.
	IgnoreWords []string `mapstructure:"ignore-words"`
}

// GlobalVarsSettings configures the global-vars linter.
type GlobalVarsSettings struct {
	// AllowStatic allows variables that only their own file can see.
	AllowStatic bool `mapstructure:"allow-static"`
	// Ignore are regexes on the names of variables that are not reported.
	Ignore []string `mapstructure:"ignore"`
}

// Values of MagicNumbersSettings.Checks: where a number is.
const (
	MagicArgument  = "argument"
	MagicArray     = "array"
	MagicAssign    = "assign"
	MagicCase      = "case"
	MagicCondition = "condition"
	MagicOperation = "operation"
	MagicReturn    = "return"
)

// MagicNumbersSettings configures the magic-numbers linter.
type MagicNumbersSettings struct {
	// Checks are the places where numbers are reported.
	Checks []string `mapstructure:"checks"`
	// IgnoreNumbers are values that are not reported, whatever their sign and form.
	IgnoreNumbers []float64 `mapstructure:"ignore-numbers"`
}

// BracesSettings configures the braces linter.
type BracesSettings struct {
	// ShortStatementLines is the number of lines from which a statement needs braces; 0 means always.
	ShortStatementLines int `mapstructure:"short-statement-lines"`
}

// ConstCastSettings configures the const-cast linter.
type ConstCastSettings struct {
	// Strict also reports casts that do not remove const or volatile.
	Strict bool `mapstructure:"strict"`
}

// NameStyle is what identifier-naming wants of the names of one kind. Empty fields are not checked.
type NameStyle struct {
	// Case is one of clang-tidy, such as "lower_case".
	Case   string `mapstructure:"case"`
	Prefix string `mapstructure:"prefix"`
	Suffix string `mapstructure:"suffix"`
	// Ignore is a POSIX regex for names that are always fine.
	Ignore string `mapstructure:"ignore"`
}

// IntegerTypesSettings configures the integer-types linter: how the types in its messages are spelled.
type IntegerTypesSettings struct {
	SignedPrefix   string `mapstructure:"signed-prefix"`
	UnsignedPrefix string `mapstructure:"unsigned-prefix"`
	Suffix         string `mapstructure:"suffix"`
}

// NamespaceCommentsSettings configures the namespace-comments linter.
type NamespaceCommentsSettings struct {
	// ShortNamespaceLines is the highest number of lines of a namespace that needs no comment.
	ShortNamespaceLines int `mapstructure:"short-namespace-lines"`
	// SpacesBeforeComments is for the fix.
	SpacesBeforeComments int `mapstructure:"spaces-before-comments"`
}

// UseNullptrSettings configures the use-nullptr linter.
type UseNullptrSettings struct {
	// NullMacros are the macros that stand for a null pointer.
	NullMacros []string `mapstructure:"null-macros"`
}

// UseOverrideSettings configures the use-override linter.
type UseOverrideSettings struct {
	// AllowFinal allows override and final together.
	AllowFinal bool `mapstructure:"allow-final"`
	// AllowVirtual allows virtual and override together.
	AllowVirtual bool `mapstructure:"allow-virtual"`
	// IgnoreDestructors does not report destructors.
	IgnoreDestructors bool `mapstructure:"ignore-destructors"`
}

// IncludeCycleSettings configures the include-cycle linter.
type IncludeCycleSettings struct {
	// Ignore are regexes on the names of headers that may be in a cycle.
	Ignore []string `mapstructure:"ignore"`
}

// InternalLinkageSettings configures the internal-linkage linter: what it looks at.
type InternalLinkageSettings struct {
	Functions bool `mapstructure:"functions"`
	Variables bool `mapstructure:"variables"`
	// Types is for C++ only.
	Types bool `mapstructure:"types"`
}

// ConstParameterSettings configures the const-parameter linter.
type ConstParameterSettings struct {
	// Callbacks also reports parameters of functions whose address is taken: const may not fit the type of the pointer.
	Callbacks bool `mapstructure:"callbacks"`
}

// UnusedValueSettings configures the unused-value linter.
type UnusedValueSettings struct {
	// Initializers also reports initial values that are replaced before anything reads them.
	Initializers bool `mapstructure:"initializers"`
}

// ReservedNamesSettings configures the reserved-names linter.
type ReservedNamesSettings struct {
	// Allow are regexes for reserved names that may be used.
	Allow []string `mapstructure:"allow"`
}

// ThreadUnsafeCallsSettings configures the thread-unsafe-calls linter.
type ThreadUnsafeCallsSettings struct {
	// FunctionSet is whose list of unsafe functions counts: posix, glibc or any.
	FunctionSet string `mapstructure:"function-set"`
}

// UnusedResultSettings configures the unused-result linter.
type UnusedResultSettings struct {
	// Functions are the names of functions whose result must be used, such as "malloc" or "std::async".
	Functions []string `mapstructure:"functions"`
	// AllowCastToVoid accepts "(void)f()".
	AllowCastToVoid bool `mapstructure:"allow-cast-to-void"`
}
