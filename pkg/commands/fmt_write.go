package commands

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
)

// replaceFile changes the content of path from old to data, with the same permissions.
// The file has the old or the new content at any time, never a part of it.
func replaceFile(path string, old, data []byte) (err error) {
	// Replace the file, not a link to it.
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}

	if err := checkReplace(path, old); err != nil {
		return err
	}

	fi, err := os.Stat(path)
	if err != nil {
		return err
	}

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

	if err := os.Chmod(f.Name(), fi.Mode().Perm()); err != nil {
		return err
	}

	return os.Rename(f.Name(), path)
}

// checkReplace makes sure that a rename does not get around a read-only file
// and does not drop what somebody else has just written.
func checkReplace(path string, old []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	now, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	if !bytes.Equal(now, old) {
		return errors.New("the file was changed while it was formatted")
	}

	return nil
}
