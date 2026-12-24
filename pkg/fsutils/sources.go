// Package fsutils holds file system helpers.
package fsutils

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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

// FindSources expands the run arguments into absolute, sorted, unique C/C++ file paths.
//
// Directories are walked recursively; a trailing "/..." is accepted for golangci-lint habit.
// Hidden directories (".git", ".cache") are skipped.
// Files named explicitly are kept whatever their extension.
// No arguments means the working directory.
func FindSources(wd string, args []string) ([]string, error) {
	if len(args) == 0 {
		args = []string{"."}
	}

	seen := map[string]bool{}

	var files []string

	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			files = append(files, p)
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

		err = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.IsDir() {
				if path != p && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}

				return nil
			}

			if d.Type().IsRegular() && IsSource(path) {
				add(path)
			}

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	slices.Sort(files)

	return files, nil
}
