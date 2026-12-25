package ccanalysis

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"slices"
	"time"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// parsing is the name in the timing for what the analyzers share: reading, lexing and parsing.
const parsing = "(parsing)"

// Linter runs analyzers. Each file is read, lexed and parsed once for all of them.
type Linter struct {
	analyzers []*Analyzer
}

// Name returns the name of the analyzer, or "native" for several.
func (l *Linter) Name() string {
	if len(l.analyzers) == 1 {
		return l.analyzers[0].Name
	}

	return "native"
}

// Desc returns the description of the analyzer.
func (l *Linter) Desc() string {
	if len(l.analyzers) == 1 {
		return l.analyzers[0].Doc
	}

	return "Runs the native linters."
}

// Merge replaces the native linters among lcs with a single one, so that they share the parsed files.
func Merge(lcs []*linter.Config) []*linter.Config {
	var (
		res       []*linter.Config
		analyzers []*Analyzer
	)

	for _, lc := range lcs {
		if l, ok := lc.Linter.(*Linter); ok {
			analyzers = append(analyzers, l.analyzers...)
		} else {
			res = append(res, lc)
		}
	}

	if len(analyzers) == 0 {
		return res
	}

	return append(res, linter.NewConfig(NewLinter(analyzers...)))
}

// Run checks all files, headers included. A file that fails does not stop the others.
func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	return toolrun.ForEach(ctx, lc.Pool, lc.Files, func(_ context.Context, path string) ([]result.Issue, error) {
		issues, err := l.checkFile(lc, path)
		if err != nil {
			return issues, fmt.Errorf("%s: %w", path, err)
		}

		return issues, nil
	})
}

func (l *Linter) checkFile(lc *linter.Context, path string) ([]result.Issue, error) {
	start := time.Now()

	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lang, ok := lc.Languages.ForPath(path)
	if !ok {
		lang = ccsyntax.C // named on the command line
	}

	f := &file{path: path, lang: lang, src: src}

	var tree *ccsyntax.Tree

	if slices.ContainsFunc(l.analyzers, func(a *Analyzer) bool { return a.Load >= LoadSyntax }) {
		tree, err = ccsyntax.ParseWith(lang, src, lc.Syntax)
		if err != nil {
			return nil, err
		}
		defer tree.Close()
	}

	if lc.Timing != nil {
		f.lex() // or it would count for the first analyzer that needs the tokens

		if tree != nil {
			tree.Root()
		}

		lc.Timing.Since(parsing, start)
	}

	var (
		issues []result.Issue
		errs   []error
	)

	for _, a := range l.analyzers {
		p := &Pass{File: path, Lang: lang, BaseDir: lc.BaseDir, Src: src, analyzer: a, file: f}
		if a.Load >= LoadSyntax {
			p.Tree = tree
		}

		start := time.Now()

		if err := runAnalyzer(p, lc.Log); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", a.Name, err))
		}

		lc.Timing.Since(a.Name, start)

		issues = append(issues, p.issues...)
	}

	return issues, errors.Join(errs...)
}

// runAnalyzer turns a panic into an error: one odd file must not end the run.
func runAnalyzer(p *Pass, log logutils.Log) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
			if log != nil {
				log.Debugf("panic in %s, %s: %v\n%s", p.analyzer.Name, p.File, r, debug.Stack())
			}
		}
	}()

	return p.analyzer.Run(p)
}
