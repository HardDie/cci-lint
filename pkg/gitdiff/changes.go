// Package gitdiff finds the lines that a change touches, for the diff modes (see ADR 012).
package gitdiff

import (
	"cmp"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Range is the lines from First to Last, both included.
type Range struct {
	First, Last int
}

// File is a changed file.
type File struct {
	// Path is absolute.
	Path string
	// Whole means that everything in the file is new, or that git can't tell the lines.
	Whole bool
	// Lines are the added and changed lines, sorted. There are none if lines were only removed.
	Lines []Range
}

// Has reports whether line, 1-based, is a changed one. Line 0, unknown, is so only in a Whole file.
func (f *File) Has(line int) bool {
	if f.Whole {
		return true
	}

	_, ok := slices.BinarySearchFunc(f.Lines, line, func(r Range, line int) int {
		switch {
		case r.Last < line:
			return -1
		case r.First > line:
			return 1
		default:
			return 0
		}
	})

	return ok
}

// Changes are the changed files. They are safe for concurrent use.
type Changes struct {
	files []File
	byKey map[string]int
	infos []fs.FileInfo
}

// NewChanges returns the changes of files, each of them named once.
// Files that are not on the disk, and symbolic links, are left out: there is nothing to lint.
func NewChanges(files ...File) *Changes {
	c := &Changes{byKey: map[string]int{}}

	files = slices.Clone(files)
	slices.SortFunc(files, func(a, b File) int { return cmp.Compare(a.Path, b.Path) })

	for _, f := range files {
		info, err := os.Lstat(f.Path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}

		c.byKey[pathKey(f.Path)] = len(c.files)
		c.files = append(c.files, f)
		c.infos = append(c.infos, info)
	}

	return c
}

// Files returns the changed files, sorted by path. They must not be modified.
func (c *Changes) Files() []File { return c.files }

// File returns the change of the file at path, an absolute path, or nil if it did not change.
// Any name of the file will do: through a link, or in another case if the file system ignores it.
func (c *Changes) File(path string) *File {
	if i, ok := c.byKey[pathKey(path)]; ok {
		return &c.files[i]
	}

	if len(c.files) == 0 {
		return nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil
	}

	for i, other := range c.infos {
		// The size is known already; SameFile has to open the files on Windows.
		if other.Size() == info.Size() && os.SameFile(other, info) {
			return &c.files[i]
		}
	}

	return nil
}

func pathKey(path string) string {
	path = filepath.Clean(path)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}

	return path
}

func changes(files map[string]File) *Changes {
	return NewChanges(slices.Collect(maps.Values(files))...)
}

// mergeLines joins two lists that have no line in common.
func mergeLines(a, b []Range) []Range {
	res := slices.Concat(a, b)
	slices.SortFunc(res, func(x, y Range) int { return cmp.Compare(x.First, y.First) })

	return res
}
