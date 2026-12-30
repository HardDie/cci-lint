// Package linter defines the interface every linter implements (see ADR 005).
package linter

import (
	"context"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
)

// Linter is a native analyzer or a wrapped external tool.
type Linter interface {
	Name() string
	Desc() string
	Run(ctx context.Context, lc *Context) ([]result.Issue, error)
}

// Context is what a linter gets for one run.
type Context struct {
	// Files are absolute paths of the C/C++ files to lint, sorted.
	Files []string
	// Mains, if not nil, are the files that MainFiles returns. They may be outside of Files.
	Mains []string
	// Languages picks the grammar of a file, with the configured language for ".h".
	Languages ccsyntax.Languages
	// Syntax helps the parser of the native linters with macros and conditionals.
	Syntax ccsyntax.Options
	// Flags finds the compiler calls of a file, with or without a compilation database.
	Flags *ccflags.Resolver
	// Tools has the usable programs that the enabled linters asked for with Config.WithTools, by name.
	Tools map[string]tools.Program
	// Pool runs the tool processes of all linters under one limit.
	Pool *toolrun.Pool
	// Cache has the results of earlier runs; nil caches nothing. Use RunTool for tools.
	Cache *toolrun.Cache
	// Cross prepares the calls of gcc cross compilers for clang tools; nil leaves them as they are.
	Cross *toolrun.Cross
	// Fix means that the fixes of the issues will be used; collecting them may cost time.
	Fix bool
	// BaseDir is the absolute directory that paths in the config are relative to.
	BaseDir string
	// Timing is nil unless the user asked for it. The runner measures the tool processes of a linter.
	Timing *Timing
	Log    logutils.Log
}

// RunTool runs a tool that Config.WithTools has asked for, or takes its output from the cache.
// It sets the path and the version of the program.
func (lc *Context) RunTool(ctx context.Context, name string, call *toolrun.Call) (*toolrun.Output, error) {
	program := lc.Tools[name]
	call.Path = program.Path

	if program.Source == config.SourceManaged {
		call.Version = "managed " + program.Wanted
	}

	return lc.Cache.Run(ctx, lc.Pool, call)
}
