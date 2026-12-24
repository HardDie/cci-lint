package lintersdb

import (
	"github.com/HardDie/cci-lint/pkg/cclinters/clangtidy"
	"github.com/HardDie/cci-lint/pkg/cclinters/compilerwarnings"
	"github.com/HardDie/cci-lint/pkg/cclinters/cppcheck"
	"github.com/HardDie/cci-lint/pkg/cclinters/includecleaner"
	"github.com/HardDie/cci-lint/pkg/cclinters/linelength"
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
// Keep entries in alphabetical order; nolintlint, once added, goes last.
// When a linter is added, WithSince must be the next minor version of cci-lint.
func (LinterBuilder) Build(cfg *config.Config) ([]*linter.Config, error) {
	if cfg == nil {
		return nil, nil
	}

	settings := &cfg.Linters.Settings

	return []*linter.Config{
		linter.NewConfig(clangtidy.New(&settings.ClangTidy)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard).
			WithCompilerFlags().
			WithTools("clang-tidy").
			WithURL("https://clang.llvm.org/extra/clang-tidy/"),
		// It runs the compiler of the user, which is not a managed tool.
		linter.NewConfig(compilerwarnings.New(&settings.CompilerWarnings)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard).
			WithCompilerFlags().
			WithURL("https://github.com/HardDie/cci-lint/tree/main/pkg/cclinters/compilerwarnings"),
		linter.NewConfig(cppcheck.New(&settings.Cppcheck)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard).
			WithCompilerFlags().
			WithTools("cppcheck").
			WithURL("https://cppcheck.sourceforge.io/"),
		// Not in the standard group: a project that never looked at its includes gets very many issues.
		linter.NewConfig(includecleaner.New(&settings.IncludeCleaner)).
			WithSince("v0.1.0").
			WithCompilerFlags().
			WithTools("clang-include-cleaner").
			WithURL("https://clangd.llvm.org/design/include-cleaner"),
		linter.NewConfig(linelength.New(&settings.LineLength)).
			WithSince("v0.1.0").
			WithGroups(config.GroupStandard, config.GroupFast).
			WithURL("https://github.com/HardDie/cci-lint/tree/main/pkg/cclinters/linelength"),
	}, nil
}
