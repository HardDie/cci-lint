// Package checkpatch runs scripts/checkpatch.pl of the Linux kernel (see ADR 011).
//
// The script is never downloaded: its license is GPL-2.0-only, and a kernel tree has its own version.
package checkpatch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

const linterName = "checkpatch"

// Linter is the checkpatch linter.
type Linter struct {
	settings config.CheckpatchSettings
}

// New returns the linter for the given settings.
func New(settings *config.CheckpatchSettings) *Linter {
	if settings == nil {
		settings = &config.CheckpatchSettings{}
	}

	return &Linter{settings: *settings}
}

func (*Linter) Name() string { return linterName }

func (*Linter) Desc() string {
	return "Checks C files with scripts/checkpatch.pl of the Linux kernel, which must be installed."
}

// Run starts the script once per file: it remembers names from one file to the next, so the
// result for a file would depend on the others.
func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	files := cFiles(lc)
	if len(files) == 0 {
		return nil, nil
	}

	s, err := l.find(lc.BaseDir)
	if err != nil {
		return nil, err
	}

	cost := func(file string) int64 {
		if fi, err := os.Stat(file); err == nil {
			return fi.Size()
		}

		return 0
	}

	failed := &failures{}

	issues, err := toolrun.ForEachBy(ctx, lc.Pool, files, cost, func(ctx context.Context, file string) ([]result.Issue, error) {
		issues, err := l.check(ctx, lc, s, file)
		if err != nil && ctx.Err() == nil {
			failed.add(file, err)
		}

		return issues, nil
	})

	issues = lc.Reportable(issues) // the same message twice in a line

	if err != nil {
		return issues, err
	}

	return issues, failed.err()
}

// cFiles leaves out C++, which the script takes for bad C.
func cFiles(lc *linter.Context) []string {
	var res []string

	for _, f := range lc.Files {
		if lang, ok := lc.Languages.ForPath(f); !ok || lang == ccsyntax.C {
			res = append(res, f)
		}
	}

	if skipped := len(lc.Files) - len(res); skipped > 0 {
		lc.Log.Infof("skipped %d C++ file(s): %s is for C", skipped, scriptName)
	}

	return res
}

func (l *Linter) check(ctx context.Context, lc *linter.Context, s *script, file string) ([]result.Issue, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	// The script reads the output of "diff", which has no lines for these.
	switch {
	case len(src) == 0:
		return nil, nil
	case bytes.IndexByte(src, 0) >= 0:
		lc.Log.Warnf("skipped %s: it is not a text file", file)
		return nil, nil
	}

	name := scriptArg(s.root, file)

	out, err := lc.Cache.Run(ctx, lc.Pool, &toolrun.Call{
		Cmd: toolrun.Cmd{
			Path: s.perl, Args: l.args(s.path, name), Dir: s.root,
			// No git: it is of use only for patches, and the script would keep a file in the project.
			Env: []string{"GIT_DIR=" + filepath.Join(os.DevNull, "none")},
		},
		Inputs:  append([]string{file}, s.inputs...),
		Content: []string{os.Getenv("PERL5OPT"), os.Getenv("PERL5LIB"), os.Getenv("PERLLIB")},
		Usable: func(out *toolrun.Output) bool {
			_, err := parse(out, name, file)
			return err == nil
		},
	})
	if err != nil {
		return nil, err
	}

	if text := bytes.TrimSpace(out.Stderr); len(text) > 0 {
		lc.Log.Debugf("%s: %s", file, text)
	}

	return parse(out, name, file)
}

// args returns the arguments of perl. Options of a .checkpatch.conf stand before them, so the
// ones that would change the file or the form of the output are turned off.
func (l *Linter) args(path, name string) []string {
	args := []string{
		path, "--no-git", "--no-fix", "--no-fix-inplace", "--no-showfile",
		// The checks that need a kernel tree read any number of its files.
		"--no-tree",
		"--file", "--terse", "--show-types", "--no-summary", "--no-color",
	}

	if l.settings.Strict {
		args = append(args, "--strict")
	}

	if n := l.settings.MaxLineLength; n > 0 {
		args = append(args, "--max-line-length="+strconv.Itoa(n))
	}

	if types := l.settings.Types; len(types) > 0 {
		args = append(args, "--types="+strings.Join(types, ","))
	}

	if ignore := l.settings.Ignore; len(ignore) > 0 {
		args = append(args, "--ignore="+strings.Join(ignore, ","))
	}

	return append(args, "--", name)
}

// plainName matches names that a shell leaves alone.
var plainName = regexp.MustCompile(`^[\w./:+][\w./:+-]*$`)

// scriptArg returns the name of file for the script, relative to root if it is in there.
//
// The script puts the name into a shell command as it is: without the quotes, a file name could
// run any program. The quotes are also in the output.
func scriptArg(root, file string) string {
	name := fsutils.RelSlash(root, file)
	if strings.HasPrefix(name, "../") {
		name = filepath.ToSlash(file)
	}

	if strings.HasPrefix(name, "-") {
		name = "./" + name
	}

	if plainName.MatchString(name) {
		return name
	}

	return "'" + strings.ReplaceAll(name, "'", `'\''`) + "'"
}

// message matches a line of the output after the name of the file.
var message = regexp.MustCompile(`^(\d+): (ERROR|WARNING|CHECK):(\w+): (.*)$`)

var severities = map[string]string{
	"ERROR": toolrun.SeverityError, "WARNING": toolrun.SeverityWarning, "CHECK": "info",
}

// parse returns the issues of file, which the script knows as name.
func parse(out *toolrun.Output, name, file string) ([]result.Issue, error) {
	// Also the code for wrong options. Without "diff" there is an issue that names no file.
	const dirty = 1

	if out.ExitCode != 0 && out.ExitCode != dirty {
		return nil, out.Failure(scriptName)
	}

	var issues []result.Issue

	for line := range strings.Lines(string(out.Stdout)) {
		rest, ok := strings.CutPrefix(line, name+":")
		if !ok {
			continue
		}

		m := message.FindStringSubmatch(strings.TrimSpace(rest))
		if m == nil {
			continue
		}

		n, err := strconv.Atoi(m[1])
		if err != nil {
			return nil, err
		}

		issues = append(issues, result.Issue{
			FromLinter: linterName, Text: strings.TrimSpace(m[4]) + " (" + m[3] + ")", Severity: severities[m[2]],
			Pos: result.Position{Filename: file, Line: max(n, 1)},
		})
	}

	if out.ExitCode == dirty && len(issues) == 0 {
		return nil, out.Failure(scriptName)
	}

	return issues, nil
}

// failures are the errors by file.
type failures struct {
	mu     sync.Mutex
	byFile map[string]error
}

func (f *failures) add(file string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.byFile == nil {
		f.byFile = map[string]error{}
	}

	f.byFile[file] = err
}

// err joins the errors. The same one, such as an option that the script does not know, is there once.
func (f *failures) err() error {
	var (
		errs  []error
		first = map[string]int{} // index in errs by text
		more  = map[int]int{}
	)

	for _, file := range slices.Sorted(maps.Keys(f.byFile)) {
		err := f.byFile[file]

		if i, ok := first[err.Error()]; ok {
			more[i]++
			continue
		}

		first[err.Error()] = len(errs)
		errs = append(errs, fmt.Errorf("can't check %s: %w", file, err))
	}

	for i, n := range more {
		errs[i] = fmt.Errorf("%w (and %d more files)", errs[i], n)
	}

	return errors.Join(errs...)
}
