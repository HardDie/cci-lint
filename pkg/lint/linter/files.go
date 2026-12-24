package linter

import (
	"fmt"
	"maps"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/HardDie/cci-lint/pkg/fsutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Typecheck is the linter name of compiler errors, whichever tool met them, as in golangci-lint.
// They mean wrong flags or broken code, not a finding of that tool. It is not in the registry.
const Typecheck = "typecheck"

// MainFiles returns the files that tools with a compiler front end should be called for.
//
// A header is checked as a part of the sources that include it: many can't be compiled alone.
// Only when there are no sources at all are the headers main files themselves.
func (lc *Context) MainFiles() []string {
	var sources []string

	for _, f := range lc.Files {
		if !fsutils.IsHeader(f) {
			sources = append(sources, f)
		}
	}

	if len(sources) == 0 {
		return lc.Files
	}

	return sources
}

// Reportable drops issues outside of lc.Files, such as in system or generated headers, and
// repeated ones: a header is seen once per source that includes it.
// Paths, which must be absolute, come out spelled as in lc.Files.
func (lc *Context) Reportable(issues []result.Issue) []result.Issue {
	files := make(map[string]string, 2*len(lc.Files))

	for _, f := range lc.Files {
		if real, err := filepath.EvalSymlinks(f); err == nil {
			files[pathKey(real)] = f
		}
	}

	for _, f := range lc.Files {
		files[pathKey(f)] = f // the name itself wins over a link to it
	}

	var (
		res   []result.Issue
		seen  = map[result.Issue]bool{}
		known = map[string]string{} // lc.Files name by reported name, "" if none
	)

	for _, issue := range issues {
		name := issue.Pos.Filename

		file, ok := known[name]
		if !ok {
			file = files[pathKey(name)]
			if file == "" {
				if real, err := filepath.EvalSymlinks(name); err == nil {
					file = files[pathKey(real)]
				}
			}

			known[name] = file
		}

		if file == "" {
			continue
		}

		issue.Pos.Filename = file
		if !seen[issue] {
			seen[issue] = true
			res = append(res, issue)
		}
	}

	return res
}

// HiddenErrors returns one Typecheck issue for each main file whose compile errors are all in
// files outside of lc.Files, such as a system header. Reportable drops those errors, and the file
// would look clean although the compiler gave up on it.
// The argument has the Typecheck issues by main file.
func (lc *Context) HiddenErrors(byFile map[string][]result.Issue) []result.Issue {
	var probes []result.Issue

	for file, errs := range byFile {
		for _, e := range errs {
			probes = append(probes, result.Issue{Text: file, Pos: result.Position{Filename: e.Pos.Filename}})
		}
	}

	if len(probes) == 0 {
		return nil
	}

	visible := map[string]bool{}
	for _, p := range lc.Reportable(probes) {
		visible[p.Text] = true
	}

	var res []result.Issue

	for _, file := range slices.Sorted(maps.Keys(byFile)) {
		if len(byFile[file]) == 0 || visible[file] {
			continue
		}

		first := byFile[file][0]

		name := fsutils.RelSlash(lc.BaseDir, first.Pos.Filename)
		if strings.HasPrefix(name, "../") {
			name = filepath.ToSlash(first.Pos.Filename)
		}

		first.Text = fmt.Sprintf("error in %s:%d: %s", name, first.Pos.Line, first.Text)
		first.Pos = result.Position{Filename: file, Line: 1} // the same for all tools: see UniqTypecheck
		res = append(res, first)
	}

	return res
}

func pathKey(path string) string {
	path = filepath.Clean(path)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}

	return path
}
