package compdb

import (
	"os"
	"path/filepath"
	"slices"
)

// HasPrecompiled reports whether a compiler that is called in dir with "-include header" reads
// a precompiled header instead: a file or, for gcc, a directory next to it.
func HasPrecompiled(dir, header string) bool {
	path := filepath.FromSlash(header)
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}

	return slices.ContainsFunc([]string{".gch", ".pch"}, func(ext string) bool {
		_, err := os.Stat(path + ext)
		return err == nil
	})
}

// WithoutPrecompiled returns the call for clang tools of another version than the compiler: they
// fail at its precompiled headers. "-Xclang -include" always reads the header itself.
func (e *Entry) WithoutPrecompiled() Entry {
	res := *e
	found := false

	for i := 1; i+1 < len(e.Arguments); i++ {
		found = found || e.Arguments[i] == "-include" && e.Arguments[i-1] != "-Xclang" && HasPrecompiled(e.Directory, e.Arguments[i+1])
	}

	if !found || e.IsCL() {
		return res
	}

	res.Arguments = nil

	// All of them, so that their order stays.
	for i := 0; i < len(e.Arguments); i++ {
		a := e.Arguments[i]
		if a == "--" {
			res.Arguments = append(res.Arguments, e.Arguments[i:]...)
			break
		}

		if a == "-include" && i > 0 && e.Arguments[i-1] != "-Xclang" && i+1 < len(e.Arguments) {
			i++
			res.Arguments = append(res.Arguments, "-Xclang", a, "-Xclang", e.Arguments[i])

			continue
		}

		res.Arguments = append(res.Arguments, a)
	}

	return res
}
