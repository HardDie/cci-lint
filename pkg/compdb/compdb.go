// Package compdb reads JSON compilation databases, compile_commands.json (see ADR 003).
//
// Format: https://clang.llvm.org/docs/JSONCompilationDatabase.html
package compdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// FileName is the usual name of a compilation database.
const FileName = "compile_commands.json"

// Entry is one compiler call. A file built several times has several entries.
type Entry struct {
	// Directory is the working directory of the call. Load makes it absolute.
	Directory string `json:"directory"`
	// File is the main source file, absolute or relative to Directory.
	File string `json:"file"`
	// Arguments are the compiler and its arguments. Load fills them from Command when absent.
	Arguments []string `json:"arguments,omitempty"`
	// Command is the call as one quoted string. Load clears it.
	Command string `json:"command,omitempty"`
	// Output is the file the call writes; optional.
	Output string `json:"output,omitempty"`
}

// Path returns the absolute, clean path of the main source file.
func (e *Entry) Path() string {
	return absPath(e.Directory, e.File)
}

// normalize checks an entry read from a database in dir.
// It makes Directory absolute and turns Command into Arguments.
func (e *Entry) normalize(dir string) error {
	switch {
	case e.File == "":
		return errors.New(`"file" is missing`)
	case e.Directory == "":
		return errors.New(`"directory" is missing`)
	}

	e.Directory = absPath(dir, e.Directory)

	if len(e.Arguments) == 0 {
		args, err := splitCommand(e.Command, isWindowsPath(e.Directory))
		if err != nil {
			return fmt.Errorf("command of %s: %w", e.File, err)
		}

		if len(args) == 0 {
			return fmt.Errorf(`%s has no "arguments" and no "command"`, e.File)
		}

		e.Arguments = args
	}

	e.Command = ""

	return nil
}

// Database is a loaded compilation database.
// It is safe for concurrent use; a nil Database has no entries.
type Database struct {
	// Path is the absolute path of the file.
	Path string
	// Entries keep the order of the file. They must not be modified.
	Entries []Entry

	byFile   map[string][]int
	includes *includeIndex
}

// Load reads the database at path. One malformed entry fails the whole file.
func Load(path string) (*Database, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("can't read compilation database: %w", err)
	}

	db := &Database{Path: path, byFile: map[string][]int{}, includes: newIncludeIndex()}

	if err := json.Unmarshal(data, &db.Entries); err != nil {
		return nil, fmt.Errorf("invalid compilation database %s: %w", path, err)
	}

	if db.Entries == nil {
		return nil, fmt.Errorf("invalid compilation database %s: not a JSON array", path)
	}

	dir := databaseDir(path)

	for i := range db.Entries {
		e := &db.Entries[i]
		if err := e.normalize(dir); err != nil {
			return nil, fmt.Errorf("invalid compilation database %s: entry %d: %w", path, i, err)
		}

		k := pathKey(e.Path())
		db.byFile[k] = append(db.byFile[k], i)
	}

	return db, nil
}

// Lookup returns the entries whose main file is the given absolute path, in database order.
func (db *Database) Lookup(file string) []Entry {
	if db == nil {
		return nil
	}

	for _, k := range lookupKeys(file) {
		if ids := db.byFile[k]; len(ids) > 0 {
			res := make([]Entry, 0, len(ids))
			for _, i := range ids {
				res = append(res, db.Entries[i])
			}

			return res
		}
	}

	return nil
}

// Find returns the databases in the usual places below root, best first:
// root, build, out, cmake-build-* sorted by name, builddir.
func Find(root string) ([]string, error) {
	items, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	dirs := []string{".", "build", "out"}

	for _, it := range items { // sorted by name
		if strings.HasPrefix(it.Name(), "cmake-build-") {
			dirs = append(dirs, it.Name())
		}
	}

	dirs = append(dirs, "builddir")

	var res []string

	for _, d := range dirs {
		p := filepath.Join(root, d, FileName)
		if isFile(p) {
			res = append(res, p)
		}
	}

	return res, nil
}

func isFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}

// absPath resolves path against dir and cleans it.
// An absolute path of another OS is kept, not joined to dir.
func absPath(dir, path string) string {
	if filepath.IsAbs(path) || strings.HasPrefix(path, "/") || isWindowsPath(path) {
		return filepath.Clean(path)
	}

	return filepath.Join(dir, path)
}

// isWindowsPath reports whether path starts with a drive ("C:\", "C:/") or is a UNC path.
func isWindowsPath(path string) bool {
	if strings.HasPrefix(path, `\\`) {
		return true
	}

	return len(path) >= 3 && path[1] == ':' && (path[2] == '\\' || path[2] == '/') &&
		(path[0]|0x20) >= 'a' && (path[0]|0x20) <= 'z'
}

// pathKey is the form in which paths are compared: clean, and lower case on Windows.
func pathKey(path string) string {
	path = filepath.Clean(path)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}

	return path
}

// lookupKeys returns the keys to try for file: as given, then with symlinks resolved.
// Build systems often write real paths while the user works in a symlinked directory.
func lookupKeys(file string) []string {
	keys := []string{pathKey(file)}

	if resolved, err := filepath.EvalSymlinks(file); err == nil {
		if k := pathKey(resolved); k != keys[0] {
			keys = append(keys, k)
		}
	}

	return keys
}
