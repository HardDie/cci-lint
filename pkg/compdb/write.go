package compdb

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Write writes entries, in order, as a database at path.
//
// The file appears complete or not at all: a temp file in the same directory is renamed over it.
// Parallel processes may write different files into one directory.
func Write(path string, entries []Entry) error {
	if entries == nil {
		entries = []Entry{} // "[]", not "null"
	}

	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // keep < > & in arguments readable
	enc.SetIndent("", "  ")

	if err := enc.Encode(entries); err != nil {
		return err
	}

	if err := writeAtomic(path, buf.Bytes()); err != nil {
		return fmt.Errorf("can't write compilation database %s: %w", path, err)
	}

	return nil
}

// writeAtomic replaces the file at path with data.
func writeAtomic(path string, data []byte) (err error) {
	// A link to the database in the build directory is common; replace its target, not the link.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}

	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}

	// The name must not end in .json: Merge may be reading the directory.
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			_ = f.Close() // a second Close is harmless
			_ = os.Remove(f.Name())
		}
	}()

	if _, err := f.Write(data); err != nil {
		return err
	}

	// Windows can't rename an open file.
	if err := f.Close(); err != nil {
		return err
	}

	if err := os.Chmod(f.Name(), mode); err != nil {
		return err
	}

	return os.Rename(f.Name(), path)
}
