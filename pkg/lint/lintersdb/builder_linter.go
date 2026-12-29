package lintersdb

import (
	"cmp"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/cclinters/allocstyle"
	"github.com/HardDie/cci-lint/pkg/cclinters/asciinames"
	"github.com/HardDie/cci-lint/pkg/cclinters/bannedapi"
	"github.com/HardDie/cci-lint/pkg/cclinters/bidichars"
	"github.com/HardDie/cci-lint/pkg/cclinters/checkpatch"
	"github.com/HardDie/cci-lint/pkg/cclinters/clangtidy"
	"github.com/HardDie/cci-lint/pkg/cclinters/classheader"
	"github.com/HardDie/cci-lint/pkg/cclinters/cognitive"
	"github.com/HardDie/cci-lint/pkg/cclinters/commentedcode"
	"github.com/HardDie/cci-lint/pkg/cclinters/commentstyle"
	"github.com/HardDie/cci-lint/pkg/cclinters/compilerwarnings"
	"github.com/HardDie/cci-lint/pkg/cclinters/conditionalcode"
	"github.com/HardDie/cci-lint/pkg/cclinters/conditioncomplexity"
	"github.com/HardDie/cci-lint/pkg/cclinters/cppcheck"
	"github.com/HardDie/cci-lint/pkg/cclinters/cyclomatic"
	"github.com/HardDie/cci-lint/pkg/cclinters/declarationplace"
	"github.com/HardDie/cci-lint/pkg/cclinters/doxygen"
	"github.com/HardDie/cci-lint/pkg/cclinters/dupl"
	"github.com/HardDie/cci-lint/pkg/cclinters/enumvalues"
	"github.com/HardDie/cci-lint/pkg/cclinters/fileheader"
	"github.com/HardDie/cci-lint/pkg/cclinters/filelength"
	"github.com/HardDie/cci-lint/pkg/cclinters/filename"
	"github.com/HardDie/cci-lint/pkg/cclinters/floatliteral"
	"github.com/HardDie/cci-lint/pkg/cclinters/functionheader"
	"github.com/HardDie/cci-lint/pkg/cclinters/functionlength"
	"github.com/HardDie/cci-lint/pkg/cclinters/globalvars"
	"github.com/HardDie/cci-lint/pkg/cclinters/gotocleanup"
	"github.com/HardDie/cci-lint/pkg/cclinters/headerguard"
	"github.com/HardDie/cci-lint/pkg/cclinters/includecleaner"
	"github.com/HardDie/cci-lint/pkg/cclinters/includeorder"
	"github.com/HardDie/cci-lint/pkg/cclinters/includestyle"
	"github.com/HardDie/cci-lint/pkg/cclinters/labelindent"
	"github.com/HardDie/cci-lint/pkg/cclinters/linelength"
	"github.com/HardDie/cci-lint/pkg/cclinters/localvars"
	"github.com/HardDie/cci-lint/pkg/cclinters/macrostyle"
	"github.com/HardDie/cci-lint/pkg/cclinters/magicnumbers"
	"github.com/HardDie/cci-lint/pkg/cclinters/memberorder"
	"github.com/HardDie/cci-lint/pkg/cclinters/misspell"
	"github.com/HardDie/cci-lint/pkg/cclinters/nestingdepth"
	"github.com/HardDie/cci-lint/pkg/cclinters/nolintlint"
	"github.com/HardDie/cci-lint/pkg/cclinters/overloads"
	"github.com/HardDie/cci-lint/pkg/cclinters/pointerchecks"
	"github.com/HardDie/cci-lint/pkg/cclinters/recursivesuffix"
	"github.com/HardDie/cci-lint/pkg/cclinters/repeatedliterals"
	"github.com/HardDie/cci-lint/pkg/cclinters/repeatedwords"
	"github.com/HardDie/cci-lint/pkg/cclinters/sectionorder"
	"github.com/HardDie/cci-lint/pkg/cclinters/singleexit"
	"github.com/HardDie/cci-lint/pkg/cclinters/switchcases"
	"github.com/HardDie/cci-lint/pkg/cclinters/todocomments"
	"github.com/HardDie/cci-lint/pkg/cclinters/typedefstyle"
	"github.com/HardDie/cci-lint/pkg/cclinters/voidparams"
	"github.com/HardDie/cci-lint/pkg/cclinters/whitespace"
	"github.com/HardDie/cci-lint/pkg/cclinters/yoda"
	"github.com/HardDie/cci-lint/pkg/cclinters/zeroinit"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

// LinterBuilder builds the built-in linters.
type LinterBuilder struct{}

// NewLinterBuilder returns the builder of built-in linters.
func NewLinterBuilder() *LinterBuilder {
	return &LinterBuilder{}
}

// Build returns every built-in linter configured from cfg.
//
// Linters for one code style are in no group: they are for presets and "enable".
//
// Keep entries in alphabetical order; nolintlint, once added, goes last.
// When a linter is added, WithSince must be the next minor version of cci-lint.
func (LinterBuilder) Build(cfg *config.Config) ([]*linter.Config, error) {
	if cfg == nil {
		return nil, nil
	}

	settings := &cfg.Linters.Settings

	lcs := []*linter.Config{
		native(allocstyle.New(&settings.AllocStyle, cfg.Run.NoReturn...), "allocstyle").
			WithSince("v0.2.0"),
		native(asciinames.New(&settings.ASCIINames), "asciinames").
			WithSince("v0.2.0").
			WithGroups(config.GroupFast),
		native(bannedapi.New(&settings.BannedAPI), "bannedapi").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(bidichars.New(), "bidichars").
			WithSince("v0.2.0").
			WithGroups(config.GroupFast),
		// It runs a script of the user, which is not a managed tool: see ADR 011.
		linter.NewConfig(checkpatch.New(&settings.Checkpatch)).
			WithSince("v0.2.0").
			WithURL("https://docs.kernel.org/dev-tools/checkpatch.html"),
		linter.NewConfig(clangtidy.New(&settings.ClangTidy)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard).
			WithCompilerFlags().
			WithTools("clang-tidy").
			WithURL("https://clang.llvm.org/extra/clang-tidy/"),
		native(classheader.New(), "classheader").
			WithSince("v0.1.0"),
		native(cognitive.New(&settings.Cognitive), "cognitive").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(commentstyle.New(&settings.CommentStyle), "commentstyle").
			WithSince("v0.2.0"),
		native(commentedcode.New(&settings.CommentedCode), "commentedcode").
			WithSince("v0.2.0"),
		// It runs the compiler of the user, which is not a managed tool.
		linter.NewConfig(compilerwarnings.New(&settings.CompilerWarnings)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard).
			WithCompilerFlags().
			WithURL("https://github.com/HardDie/cci-lint/tree/main/pkg/cclinters/compilerwarnings"),
		native(conditioncomplexity.New(&settings.ConditionComplexity), "conditioncomplexity").
			WithSince("v0.2.0"),
		native(conditionalcode.New(&settings.ConditionalCode), "conditionalcode").
			WithSince("v0.2.0"),
		linter.NewConfig(cppcheck.New(&settings.Cppcheck)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard).
			WithCompilerFlags().
			WithTools("cppcheck").
			WithURL("https://cppcheck.sourceforge.io/"),
		native(cyclomatic.New(&settings.Cyclomatic), "cyclomatic").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(declarationplace.New(&settings.DeclarationPlace), "declarationplace").
			WithSince("v0.2.0"),
		native(doxygen.New(&settings.Doxygen), "doxygen").
			WithSince("v0.2.0"),
		// Not native: it compares files with each other.
		linter.NewConfig(dupl.New(&settings.Dupl)).
			WithSince("v0.2.0").
			WithGroups(config.GroupFast).
			WithURL("https://github.com/HardDie/cci-lint/tree/main/pkg/cclinters/dupl"),
		native(enumvalues.New(), "enumvalues").
			WithSince("v0.2.0"),
		native(fileheader.New(&settings.FileHeader), "fileheader").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(filelength.New(&settings.FileLength), "filelength").
			WithSince("v0.2.0"),
		native(filename.New(&settings.FileName), "filename").
			WithSince("v0.1.0"),
		native(floatliteral.New(&settings.FloatLiteral), "floatliteral").
			WithSince("v0.1.0"),
		native(functionheader.New(&settings.FunctionHeader), "functionheader").
			WithSince("v0.1.0"),
		native(functionlength.New(&settings.FunctionLength), "functionlength").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(globalvars.New(&settings.GlobalVars), "globalvars").
			WithSince("v0.2.0"),
		native(gotocleanup.New(&settings.GotoCleanup), "gotocleanup").
			WithSince("v0.2.0"),
		native(headerguard.New(&settings.HeaderGuard), "headerguard").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		// Not in the standard group: a project that never looked at its includes gets very many issues.
		linter.NewConfig(includecleaner.New(&settings.IncludeCleaner)).
			WithSince("v0.1.0").
			WithCompilerFlags().
			WithTools("clang-include-cleaner").
			WithURL("https://clangd.llvm.org/design/include-cleaner"),
		native(includeorder.New(&settings.IncludeOrder), "includeorder").
			WithSince("v0.2.1"),
		native(includestyle.New(&settings.IncludeStyle), "includestyle").
			WithSince("v0.2.0"),
		native(labelindent.New(&settings.LabelIndent), "labelindent").
			WithSince("v0.2.0"),
		native(linelength.New(&settings.LineLength), "linelength").
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard, config.GroupFast),
		native(localvars.New(&settings.LocalVars), "localvars").
			WithSince("v0.2.0"),
		native(macrostyle.New(&settings.MacroStyle), "macrostyle").
			WithSince("v0.2.0"),
		native(magicnumbers.New(&settings.MagicNumbers), "magicnumbers").
			WithSince("v0.2.0"),
		native(memberorder.New(&settings.MemberOrder), "memberorder").
			WithSince("v0.1.0"),
		native(misspell.New(&settings.Misspell), "misspell").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(nestingdepth.New(&settings.NestingDepth), "nestingdepth").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(overloads.New(), "overloads").
			WithSince("v0.1.0"),
		native(pointerchecks.New(&settings.PointerChecks, cfg.Run.NoReturn...), "pointerchecks").
			WithSince("v0.2.0"),
		native(recursivesuffix.New(&settings.RecursiveSuffix), "recursivesuffix").
			WithSince("v0.1.0"),
		native(repeatedliterals.New(&settings.RepeatedLiterals), "repeatedliterals").
			WithSince("v0.2.0").
			WithGroups(config.GroupFast),
		native(repeatedwords.New(&settings.RepeatedWords), "repeatedwords").
			WithSince("v0.2.0").
			WithGroups(config.GroupFast),
		native(sectionorder.New(&settings.SectionOrder), "sectionorder").
			WithSince("v0.2.0"),
		native(singleexit.New(&settings.SingleExit), "singleexit").
			WithSince("v0.2.0"),
		native(switchcases.New(&settings.SwitchCases, cfg.Run.NoReturn...), "switchcases").
			WithSince("v0.2.0"),
		native(todocomments.New(&settings.TodoComments), "todocomments").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(typedefstyle.New(&settings.TypedefStyle), "typedefstyle").
			WithSince("v0.2.0"),
		native(voidparams.New(), "voidparams").
			WithSince("v0.1.0"),
		native(whitespace.New(&settings.Whitespace), "whitespace").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
		native(yoda.New(&settings.Yoda), "yoda").
			WithSince("v0.2.0"),
		native(zeroinit.New(&settings.ZeroInit), "zeroinit").
			WithSince("v0.2.0"),
		// Last, also in the config schema: it judges the directives for the others.
		native(nolintlint.New(&settings.Nolintlint), "nolintlint").
			WithSince("v0.1.0").
			WithGroups(config.GroupFast),
	}

	// A linter may have a part in both tables: see ADR 020.
	insert := func(lc *linter.Config) {
		i, found := slices.BinarySearchFunc(lcs[:len(lcs)-1], lc.Name(), func(lc *linter.Config, name string) int {
			return strings.Compare(lc.Name(), name)
		})

		if found {
			lcs[i] = linter.Combine(lcs[i], lc)
		} else {
			lcs = slices.Insert(lcs, i, lc)
		}
	}

	// These come from one table in each package: see ADR 018 and 019.
	for _, c := range clangtidy.NamedChecks(settings) {
		insert(linter.NewConfig(clangtidy.NewNamed(c)).
			WithSince(cmp.Or(c.Since, "v0.2.3")).
			WithCompilerFlags().
			WithTools("clang-tidy").
			WithURL(c.URL()))
	}

	for _, c := range cppcheck.NamedChecks(settings) {
		insert(linter.NewConfig(cppcheck.NewNamed(c)).
			WithSince("v0.2.4").
			WithCompilerFlags().
			WithTools("cppcheck").
			WithURL("https://cppcheck.sourceforge.io/"))
	}

	return lcs, nil
}

// native returns the entry of a linter from pkg/cclinters/<pkg>.
func native(a *ccanalysis.Analyzer, pkg string) *linter.Config {
	return linter.NewConfig(ccanalysis.NewLinter(a)).
		WithURL("https://github.com/HardDie/cci-lint/tree/main/pkg/cclinters/" + pkg)
}
