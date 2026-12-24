package tools

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	// staleAge is the age of temp directories that belong to killed processes.
	staleAge = 24 * time.Hour
	// publishTries limits the attempts to move a release into place, about 3 seconds in total.
	publishTries = 6
)

// Install downloads a build, checks it and puts it into the cache, unless it is already there.
// It returns the path of the program.
//
// The release appears complete or not at all, also when ctx is canceled.
// A file that differs from the manifest gives a *MismatchError.
func (s *Store) Install(ctx context.Context, tool, release string, b Build) (string, error) {
	bin, ok := s.Lookup(tool, release, b)
	if ok {
		return bin, nil
	}

	if err := s.install(ctx, tool, release, b); err != nil {
		return "", fmt.Errorf("can't install %s %s: %w", tool, release, err)
	}

	return bin, nil
}

func (s *Store) install(ctx context.Context, tool, release string, b Build) error {
	temp := filepath.Join(s.dir, tempName)
	if err := os.MkdirAll(temp, 0o755); err != nil {
		return err
	}

	removeStale(temp)

	work, err := os.MkdirTemp(temp, tool+"-*")
	if err != nil {
		return err
	}

	defer func() { _ = os.RemoveAll(work) }() // what is left is removed as stale later

	// Verify all the files before using any of them.
	downloads := make([]string, len(b.Files))
	for i, f := range b.Files {
		downloads[i] = filepath.Join(work, strconv.Itoa(i))

		if err := s.fetch(ctx, f, downloads[i]); err != nil {
			return err
		}
	}

	// Unlike work, which is private, this directory gets the usual permissions.
	dir := filepath.Join(work, "release")
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}

	if err := assemble(ctx, dir, b, downloads, s.unpack); err != nil {
		return err
	}

	return s.publish(ctx, dir, work, tool, release, b)
}

// removeStale removes the temp directories of killed processes.
func removeStale(temp string) {
	items, err := os.ReadDir(temp)
	if err != nil {
		return
	}

	for _, it := range items {
		if fi, err := it.Info(); err == nil && time.Since(fi.ModTime()) > staleAge {
			_ = os.RemoveAll(filepath.Join(temp, it.Name()))
		}
	}
}

// assemble makes a complete release in the empty directory dir of verified downloads.
func assemble(ctx context.Context, dir string, b Build, downloads []string, limit int64) error {
	root, err := os.OpenRoot(dir) // nothing below can get out of it
	if err != nil {
		return err
	}
	defer root.Close()

	// Archives go last: they can't replace existing files, and their links are not there yet.
	for i, f := range b.Files {
		if f.Archive != "" {
			continue
		}

		name, err := filepath.Localize(f.Path)
		if err != nil {
			return fmt.Errorf("bad path %q: %w", f.Path, err)
		}

		if err := root.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}

		if err := os.Rename(downloads[i], filepath.Join(dir, name)); err != nil {
			return err
		}
	}

	u := &unpacker{ctx: ctx, root: root, left: limit}

	for i, f := range b.Files {
		if f.Archive == "" {
			continue
		}

		if err := u.unpack(downloads[i], f.Archive, f.Path); err != nil {
			return fmt.Errorf("can't unpack %s: %w", f.URL, err)
		}
	}

	if err := checkLinks(root); err != nil {
		return err
	}

	fi, err := root.Stat(filepath.FromSlash(b.Bin))
	if err != nil {
		return fmt.Errorf("no program in the release: %w", err)
	}

	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file", b.Bin)
	}

	// Keep what umask left of the other permissions.
	mode := fi.Mode().Perm()
	if err := root.Chmod(filepath.FromSlash(b.Bin), mode|mode&0o444>>2); err != nil {
		return err
	}

	return writeMarker(root, b)
}

func writeMarker(root *os.Root, b Build) error {
	f, err := root.OpenFile(markerName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}

	_, err = f.WriteString(marker(b))

	return errors.Join(err, f.Close())
}

// publish moves the release in dir to its final place.
//
// An existing directory can't be replaced in one step on any system. It is either the same release,
// just installed by another process, or a broken one, which goes to work to be removed.
func (s *Store) publish(ctx context.Context, dir, work, tool, release string, b Build) error {
	final := s.ReleaseDir(tool, release)
	if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
		return err
	}

	var err error

	// Retries are for Windows, where a virus scanner may hold new files open for a moment.
	for i := range publishTries {
		if i > 0 {
			if err := sleep(ctx, 100*time.Millisecond<<(i-1)); err != nil {
				return err
			}
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		if err = os.Rename(dir, final); err == nil {
			return nil
		}

		if _, ok := s.Lookup(tool, release, b); ok {
			return nil
		}

		if os.Rename(final, filepath.Join(work, "old"+strconv.Itoa(i))) == nil {
			if err = os.Rename(dir, final); err == nil {
				return nil
			}
		}
	}

	// The other process may have been the last one to try.
	if _, ok := s.Lookup(tool, release, b); ok {
		return nil
	}

	return err
}

// sleep waits for d or until ctx is done.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
