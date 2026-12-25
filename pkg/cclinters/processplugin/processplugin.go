// Package processplugin runs linters that are programs of their own: a JSON request on stdin,
// a JSON response on stdout (see ADR 005).
package processplugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// Linter is one plugin.
type Linter struct {
	name     string
	settings config.CustomLinter
}

// New returns the linter for "linters.custom.<name>".
func New(name string, settings *config.CustomLinter) *Linter {
	return &Linter{name: name, settings: *settings}
}

func (l *Linter) Name() string { return l.name }

func (l *Linter) Desc() string {
	if l.settings.Description != "" {
		return l.settings.Description
	}

	return "Runs the plugin " + l.settings.Path + "."
}

// Run starts the program once for all files. The runner adds the name of the plugin to errors.
func (l *Linter) Run(ctx context.Context, lc *linter.Context) ([]result.Issue, error) {
	path, err := l.program(lc.BaseDir)
	if err != nil {
		return nil, err
	}

	stdin, err := json.Marshal(l.request(lc))
	if err != nil {
		return nil, fmt.Errorf("can't write the settings as JSON: %w", err)
	}

	out, err := lc.Pool.Run(ctx, toolrun.Cmd{Path: path, Args: l.settings.Args, Dir: lc.BaseDir, Stdin: stdin, Timeout: l.timeout()})
	if err != nil {
		return nil, startError(err)
	}

	for line := range strings.Lines(string(out.Stderr)) {
		if line = strings.TrimSpace(line); line != "" {
			lc.Log.Debugf("%s", line)
		}
	}

	res, err := parseResponse(out.Stdout)

	switch {
	case err != nil && out.ExitCode != 0 && tail(out.Stderr) == "":
		return nil, fmt.Errorf("%s failed with exit code %d: %w", l.settings.Path, out.ExitCode, err)
	case err != nil && out.ExitCode != 0: // stderr tells more than the missing response
		return nil, fmt.Errorf("%s failed with exit code %d%s", l.settings.Path, out.ExitCode, tail(out.Stderr))
	case err != nil:
		return nil, fmt.Errorf("%s: %w%s", l.settings.Path, err, tail(out.Stderr))
	}

	issues, err := l.issues(lc, res)

	switch {
	case err != nil:
		return nil, err
	case strings.TrimSpace(res.Error) != "":
		err = fmt.Errorf("%s: %s", l.settings.Path, strings.TrimSpace(res.Error))
	case out.ExitCode != 0:
		err = fmt.Errorf("%s failed with exit code %d%s", l.settings.Path, out.ExitCode, tail(out.Stderr))
	}

	return issues, err
}

// program finds the program: a bare name in PATH, a path relative to dir.
func (l *Linter) program(dir string) (string, error) {
	name := l.settings.Path

	if strings.ContainsRune(name, '/') || strings.ContainsRune(name, filepath.Separator) {
		name = filepath.FromSlash(name)
		if !filepath.IsAbs(name) {
			name = filepath.Join(dir, name)
		}
	}

	path, err := exec.LookPath(name)
	if err != nil {
		hint := ""
		if errors.Is(err, fs.ErrPermission) {
			hint = "; is it executable?"
		}

		// Its own text quotes the name, which doubles the backslashes of Windows.
		var lookErr *exec.Error
		if errors.As(err, &lookErr) {
			err = lookErr.Err
		}

		return "", fmt.Errorf("can't find the program of linters.custom.%s.path: %s: %w%s", l.name, name, err, hint)
	}

	return path, nil
}

// startError explains the errors of the OS for scripts that it can't start.
func startError(err error) error {
	const badExeFormat = syscall.Errno(193) // ERROR_BAD_EXE_FORMAT of Windows, unused elsewhere

	if errors.Is(err, syscall.ENOEXEC) || errors.Is(err, badExeFormat) || errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w; a script needs a \"#!\" line with an installed interpreter, "+
			"or the interpreter as \"path\" and the script in \"args\", which also works on Windows", err)
	}

	return err
}

func (l *Linter) request(lc *linter.Context) *request {
	req := &request{
		Version: protocolVersion, Linter: l.name, BaseDir: lc.BaseDir, Fix: lc.Fix,
		Settings: l.settings.Settings, Files: []file{},
	}

	if req.Settings == nil {
		req.Settings = map[string]any{}
	}

	describe := func(path string) file {
		lang, ok := lc.Languages.ForPath(path)
		if !ok {
			lang = ccsyntax.C // as for the native linters
		}

		return file{Path: path, Language: lang.String()}
	}

	for _, path := range lc.Files {
		req.Files = append(req.Files, describe(path))
	}

	if !l.settings.CompilerFlags {
		return req
	}

	for _, path := range lc.MainFiles() {
		main := mainFile{file: describe(path)}

		for _, entry := range lc.Flags.ForFile(path).Entries {
			entry = entry.ForCheck()
			call := compileCommand{Directory: entry.Directory, Arguments: entry.Arguments}

			// Builds that differ only in the output file, such as static and shared libraries.
			if !slices.ContainsFunc(main.CompileCommands, func(c compileCommand) bool {
				return c.Directory == call.Directory && slices.Equal(c.Arguments, call.Arguments)
			}) {
				main.CompileCommands = append(main.CompileCommands, call)
			}
		}

		req.MainFiles = append(req.MainFiles, main)
	}

	return req
}

// issues returns the issues in the linted files. A fix that can't be right is an error.
func (l *Linter) issues(lc *linter.Context, res *response) ([]result.Issue, error) {
	var all []result.Issue

	for i := range res.Issues {
		issue := &res.Issues[i]

		name := filepath.FromSlash(issue.File)
		if !filepath.IsAbs(name) {
			name = filepath.Join(lc.BaseDir, name)
		}

		all = append(all, result.Issue{
			FromLinter: l.name, Text: issue.Text, Severity: strings.TrimSpace(issue.Severity),
			Pos: result.Position{Filename: filepath.Clean(name), Line: *issue.Line, Column: issue.Column},
			Fix: issue.resultFix(),
		})
	}

	issues := lc.Reportable(all)
	if dropped := len(all) - len(issues); dropped > 0 {
		lc.Log.Debugf("dropped %d issue(s): repeated, or outside of the linted files", dropped)
	}

	sizes := map[string]int64{}

	for _, issue := range issues {
		if issue.Fix == nil {
			continue
		}

		name := issue.Pos.Filename

		size, ok := sizes[name]
		if !ok {
			fi, err := os.Stat(name)
			if err != nil {
				return nil, err
			}

			size = fi.Size()
			sizes[name] = size
		}

		edits := issue.Fix.Edits
		if end := edits[len(edits)-1].End; int64(end) > size { // they are in order
			return nil, fmt.Errorf("%s: the fix of %q at %s:%d ends at byte %d, but the file has %d",
				l.settings.Path, issue.Text, name, issue.Pos.Line, end, size)
		}

		for i := range edits {
			edits[i].Filename = name
		}
	}

	return issues, nil
}

// tail is the end of stderr for an error message: a traceback has its reason in the last line.
func tail(stderr []byte) string {
	const maxLines = 10

	text := strings.TrimSpace(string(stderr))
	if text == "" {
		return ""
	}

	lines := strings.Split(text, "\n")
	if len(lines) > maxLines {
		lines = append([]string{"..."}, lines[len(lines)-maxLines:]...)
	}

	return ": " + strings.Join(lines, "\n")
}

// timeout is not that of the tools, which is meant for one file.
func (l *Linter) timeout() time.Duration {
	if l.settings.Timeout > 0 {
		return l.settings.Timeout
	}

	return toolrun.NoTimeout
}
