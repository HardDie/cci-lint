// Package fsutils holds file system helpers.
package fsutils

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// sourceExts are the file extensions treated as C/C++ sources and headers.
var sourceExts = map[string]bool{
	".c": true, ".h": true,
	".cc": true, ".cpp": true, ".cxx": true, ".c++": true,
	".hh": true, ".hpp": true, ".hxx": true, ".h++": true,
	".inl": true, ".ipp": true, ".tcc": true,
}

// IsSource reports whether path has a C/C++ extension.
func IsSource(path string) bool {
	return sourceExts[strings.ToLower(filepath.Ext(path))]
}

// headerExts are the sourceExts that are included, not compiled on their own.
var headerExts = map[string]bool{
	".h": true, ".hh": true, ".hpp": true, ".hxx": true, ".h++": true,
	".inl": true, ".ipp": true, ".tcc": true,
}

// IsHeader reports whether path has a C/C++ header extension.
func IsHeader(path string) bool {
	return headerExts[strings.ToLower(filepath.Ext(path))]
}

// Options select which files a directory walk returns.
//
// They never apply to files and directories named in the arguments.
type Options struct {
	// Base is what SkipDirs paths are relative to.
	Base string
	// SkipDirs match directories that are not walked.
	SkipDirs []*regexp.Regexp
	// SkipFile, if set, reports whether to leave out a source file.
	SkipFile func(path string) (bool, error)
}

// Sources is the result of FindSources.
type Sources struct {
	// Files are absolute, sorted and unique.
	Files []string
	// SkippedDirs matched Options.SkipDirs.
	SkippedDirs []string
	// SkippedFiles were left out by Options.SkipFile.
	SkippedFiles []string
}

// RelSlash returns path relative to base with "/" separators.
// It returns the whole path when base is empty or on another volume.
func RelSlash(base, path string) string {
	if base != "" {
		if r, err := filepath.Rel(base, path); err == nil {
			path = r
		}
	}

	return filepath.ToSlash(path)
}

// matchDir reports whether re matches a directory, written with or without a final "/".
func matchDir(re *regexp.Regexp, dir string) bool {
	return re.MatchString(dir) || re.MatchString(dir+"/")
}

// patternsFor returns the skip patterns that apply below root.
// A pattern that matches root or one of its parents is dropped:
// the user named that directory, so it must be walked.
func (o Options) patternsFor(root string) []*regexp.Regexp {
	var out []*regexp.Regexp

	for _, re := range o.SkipDirs {
		hit := false
		for d := RelSlash(o.Base, root); d != "." && d != "/" && !hit; d = path.Dir(d) {
			hit = matchDir(re, d)
		}

		if !hit {
			out = append(out, re)
		}
	}

	return out
}

// FindSources expands the run arguments into absolute, sorted, unique C/C++ file paths.
//
// Directories are walked recursively; a trailing "/..." is accepted for golangci-lint habit.
// Hidden directories (".git", ".cache") are skipped.
// Files named explicitly are kept whatever their extension and opts.
// No arguments means the working directory.
func FindSources(wd string, args []string, opts Options) (*Sources, error) {
	if len(args) == 0 {
		args = []string{"."}
	}

	seen := map[string]bool{}

	res := &Sources{}
	skippedDirs := map[string]bool{}
	skippedFiles := map[string]bool{}

	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			res.Files = append(res.Files, p)
		}
	}

	for _, arg := range args {
		arg = strings.TrimSuffix(filepath.ToSlash(arg), "/...")
		if arg == "" {
			arg = "."
		}

		p := filepath.FromSlash(arg)
		if !filepath.IsAbs(p) {
			p = filepath.Join(wd, p)
		}

		fi, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("can't read %s: %w", arg, err)
		}

		if !fi.IsDir() {
			add(p)
			continue
		}

		skipDirs := opts.patternsFor(p)

		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.IsDir() {
				if path != p && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}

				if path != p && slices.ContainsFunc(skipDirs, func(re *regexp.Regexp) bool {
					return matchDir(re, RelSlash(opts.Base, path))
				}) {
					skippedDirs[path] = true
					return filepath.SkipDir
				}

				return nil
			}

			if !d.Type().IsRegular() || !IsSource(path) || seen[path] {
				return nil
			}

			if opts.SkipFile != nil {
				skip, err := opts.SkipFile(path)
				if err != nil {
					return err
				}

				if skip {
					skippedFiles[path] = true
					return nil
				}
			}

			add(path)

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	slices.Sort(res.Files)

	res.SkippedDirs = slices.Sorted(maps.Keys(skippedDirs))

	// A file can be skipped by one argument and named by a later one.
	maps.DeleteFunc(skippedFiles, func(p string, _ bool) bool { return seen[p] })
	res.SkippedFiles = slices.Sorted(maps.Keys(skippedFiles))

	return res, nil
}
