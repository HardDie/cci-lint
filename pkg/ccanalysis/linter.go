package ccanalysis

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sync"
	"time"

	"github.com/HardDie/cci-lint/pkg/cache"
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
	var (
		skipped unread
		salt    = l.cacheSalt(lc)
	)

	issues, err := toolrun.ForEach(ctx, lc.Pool, lc.Files, func(ctx context.Context, path string) (issues []result.Issue, err error) {
		if canceled := lc.Pool.Do(ctx, func() { issues, err = l.checkFile(lc, path, salt, &skipped) }); canceled != nil {
			return nil, canceled
		}

		if err != nil {
			return issues, fmt.Errorf("%s: %w", path, err)
		}

		return issues, nil
	})

	if ctx.Err() == nil && lc.Log != nil {
		skipped.report(lc.Log, lc.BaseDir)
	}

	return issues, err
}

// unread counts the functions that linters stay quiet about because the parser did not
// understand them.
type unread struct {
	mu     sync.Mutex
	total  int
	byFile map[string][]ccsyntax.Position
}

func (u *unread) add(path string, total int, positions []ccsyntax.Position) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.total += total

	if len(positions) > 0 {
		if u.byFile == nil {
			u.byFile = map[string][]ccsyntax.Position{}
		}

		u.byFile[path] = positions
	}
}

func (u *unread) report(log logutils.Log, baseDir string) {
	var (
		count int
		worst string
	)

	for _, path := range slices.Sorted(maps.Keys(u.byFile)) {
		positions := u.byFile[path]
		count += len(positions)

		if len(positions) > len(u.byFile[worst]) {
			worst = path
		}

		for _, pos := range positions {
			log.Debugf("can't read the function at %s:%d", path, pos.Line)
		}
	}

	if count > 0 {
		name := worst
		if rel, err := filepath.Rel(baseDir, worst); err == nil && filepath.IsLocal(rel) {
			name = rel
		}

		log.Warnf("%d of %d functions were not checked by native linters, because the parser can't read them, "+
			"the most in %s (%d); unknown macros are the usual reason, see run.macros.known; -v lists the functions",
			count, u.total, name, len(u.byFile[worst]))
	}
}

func (l *Linter) checkFile(lc *linter.Context, path string, salt *cache.Key, skipped *unread) ([]result.Issue, error) {
	start := time.Now()

	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lang, ok := lc.Languages.ForPath(path)
	if !ok {
		lang = ccsyntax.C // named on the command line
	}

	var (
		key   cache.Key
		found cached
	)

	if salt != nil {
		key = cache.NewKey(string(salt[:]), path, lang.String()).AddBytes(src).Key()

		if lc.Cache.Store.Get(key, &found) && found.current() {
			skipped.add(path, found.Functions, found.Unread)
			return found.Issues, nil
		}
	}

	found = cached{}
	f := &file{path: path, lang: lang, src: src}

	var tree *ccsyntax.Tree

	if slices.ContainsFunc(l.analyzers, func(a *Analyzer) bool { return a.Load >= LoadSyntax }) {
		tree, err = ccsyntax.ParseWith(lang, src, lc.Syntax)
		if err != nil {
			return nil, err
		}
		defer tree.Close()

		found.Functions, found.Unread = tree.Functions()
		skipped.add(path, found.Functions, found.Unread)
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

	if salt != nil && len(errs) == 0 {
		found.Issues, found.Probes = issues, f.probes
		lc.Cache.Store.Put(key, &found)
	}

	return issues, errors.Join(errs...)
}

// cached is the result for one file.
type cached struct {
	Issues []result.Issue
	// Functions and Unread are for the warning about code that the parser did not understand.
	Functions int
	Unread    []ccsyntax.Position
	// Probes has the answers of Pass.FileExists that the issues depend on.
	Probes map[string]bool
}

// current reports whether the files that the analyzers looked for are still there or still missing.
func (c *cached) current() bool {
	for path, found := range c.Probes {
		if isFile(path) != found {
			return false
		}
	}

	return true
}

// cacheSalt returns the part of the keys that all files share, or nil if nothing can be cached.
func (l *Linter) cacheSalt(lc *linter.Context) *cache.Key {
	if lc.Cache == nil || lc.Cache.Store == nil {
		return nil
	}

	b := cache.NewKey("native", lc.Cache.Salt, lc.Cache.Settings, lc.BaseDir)

	for _, a := range l.analyzers {
		b.Add(a.Name).Add(a.Inputs...)

		for _, path := range a.Inputs {
			if path = filepath.FromSlash(path); !filepath.IsAbs(path) {
				path = filepath.Join(lc.BaseDir, path)
			}

			sum, err := lc.Cache.Files.Hash(path)
			if err != nil {
				return nil // the linter will tell
			}

			b.Add(sum)
		}
	}

	key := b.Key()

	return &key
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
