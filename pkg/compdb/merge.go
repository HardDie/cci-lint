package compdb

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrNoEntries is returned by Merge when the inputs have no entries.
var ErrNoEntries = errors.New("no compilation database entries found")

// Merge writes the entries of all inputs into one database at output and returns their number.
// On error the output is not touched.
//
// An input is a file for ReadFragments or a directory. A directory stands for every *.json file
// below it, in lexical order, except the output and files named compile_commands.json:
// those are results of a merge, and may be older than the fragments.
//
// Entries keep their order. An entry with the same main file and the same output as an earlier one
// is a rebuild and takes its place; the same file built into different outputs keeps all entries.
//
// Root is the project directory for Relative; without it the entries are written as they are.
func Merge(output string, inputs []string, root string) (int, error) {
	var entries []Entry

	for _, in := range inputs {
		files, err := fragmentFiles(in, output)
		if err != nil {
			return 0, err
		}

		for _, f := range files {
			res, err := ReadFragments(f)
			if err != nil {
				return 0, err
			}

			entries = append(entries, res...)
		}
	}

	if len(entries) == 0 {
		return 0, ErrNoEntries
	}

	entries = dedupe(entries)

	return len(entries), Write(output, Relative(entries, output, root))
}

// ReadFragments reads the entries of one file: a database array, or the output of clang -MJ,
// which is objects that each end with a comma. An empty file has no entries.
//
// Entries are checked like in Load but returned as written, with one exception:
// a relative directory becomes absolute, so an entry can move to a database elsewhere.
func ReadFragments(path string) ([]Entry, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("can't read compilation database: %w", err)
	}

	data = bytes.TrimSpace(data)
	if !bytes.HasPrefix(data, []byte("[")) {
		data = bytes.TrimSuffix(data, []byte(","))
		data = append(append([]byte("["), data...), ']')
	}

	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("invalid compilation database %s: %w", path, err)
	}

	dir := databaseDir(path)

	for i := range entries {
		e := entries[i]
		if err := e.normalize(dir); err != nil {
			return nil, fmt.Errorf("invalid compilation database %s: entry %d: %w", path, i, err)
		}

		if !isAbsPath(entries[i].Directory) {
			entries[i].Directory = e.Directory
		}
	}

	return entries, nil
}

// fragmentFiles returns the files that the input stands for; see Merge.
func fragmentFiles(input, output string) ([]string, error) {
	fi, err := os.Stat(input)
	if err != nil {
		return nil, fmt.Errorf("can't read compilation database: %w", err)
	}

	if !fi.IsDir() {
		return []string{input}, nil
	}

	outInfo, _ := os.Stat(output) // nil when there is no output yet

	var files []string

	// Unlike filepath.WalkDir, this enters an input that is a symlink.
	err = fs.WalkDir(os.DirFS(input), ".", func(name string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		p := filepath.Join(input, filepath.FromSlash(name))
		if filepath.Ext(p) != ".json" || filepath.Base(p) == FileName {
			return nil
		}

		// Stat follows symlinks; a dangling one is not a fragment.
		fi, err := os.Stat(p)
		if err != nil || !fi.Mode().IsRegular() || os.SameFile(fi, outInfo) {
			return nil //nolint:nilerr // see above
		}

		files = append(files, p)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("can't read directory %s: %w", input, err)
	}

	return files, nil
}

// dedupe keeps the last entry of each file and output, in the place of the first one.
func dedupe(entries []Entry) []Entry {
	type key struct{ file, output string }

	// One build may record the real path of the project, and an older entry a path with symlinks.
	dirs := map[string]string{}
	resolve := func(path string) string {
		dir := filepath.Dir(path)

		resolved, ok := dirs[dir]
		if !ok {
			var err error
			if resolved, err = filepath.EvalSymlinks(dir); err != nil {
				resolved = dir
			}

			dirs[dir] = resolved
		}

		return pathKey(filepath.Join(resolved, filepath.Base(path)))
	}

	seen := make(map[key]int, len(entries))
	res := make([]Entry, 0, len(entries))

	for _, e := range entries {
		k := key{file: resolve(e.Path())}
		if out := outputOf(e); out != "" {
			k.output = resolve(absPath(e.Directory, out))
		}

		if i, ok := seen[k]; ok {
			res[i] = e
			continue
		}

		seen[k] = len(res)
		res = append(res, e)
	}

	return res
}

// outputOf returns the output of an entry, or "". The field is optional and many generators
// leave it out, so the arguments are searched for "-o x", then for -ox and /Fox (MSVC).
func outputOf(e Entry) string {
	if e.Output != "" {
		return e.Output
	}

	args := e.Arguments
	if len(args) == 0 {
		args, _ = splitCommand(e.Command, isWindowsPath(e.Directory)) // ReadFragments checked it
	}

	var attached string

	for i, a := range args {
		if a == "-o" && i+1 < len(args) {
			return args[i+1]
		}

		for _, prefix := range []string{"-o", "/Fo", "-Fo"} {
			if out, ok := strings.CutPrefix(a, prefix); ok {
				attached = out
			}
		}
	}

	return attached
}

// isAbsPath reports whether path is absolute on this or another OS; see absPath.
func isAbsPath(path string) bool {
	return filepath.IsAbs(path) || strings.HasPrefix(path, "/") || isWindowsPath(path)
}

// SplitCommand splits a command line into arguments, by Windows or by POSIX shell rules.
func SplitCommand(cmd string, windows bool) ([]string, error) {
	return splitCommand(cmd, windows)
}
