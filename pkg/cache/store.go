package cache

import (
	"compress/gzip"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync/atomic"
	"time"

	"github.com/HardDie/cci-lint/pkg/logutils"
)

// EnvDir names the variable that replaces the default directory of the cache.
const EnvDir = "CCI_LINT_CACHE_DIR"

const (
	// MaxAge is how long a result stays that no run has used.
	MaxAge = 7 * 24 * time.Hour
	// trimEvery is the time between two searches for old results.
	trimEvery = 24 * time.Hour
	// touchAfter is the age from which a used result gets a new time. Not each use writes.
	touchAfter = time.Hour

	trimName = "trimmed"
)

// Store is a directory with results, <first two digits of the key>/<key>.
//
// Any number of processes may use it at the same time. A nil Store is empty and keeps nothing.
type Store struct {
	dir string
	log logutils.Log

	hits, misses atomic.Int64
	failed       atomic.Bool
}

// Open returns the cache of the user, or the one set in the environment. It touches no files.
func Open(log logutils.Log) (*Store, error) {
	dir := os.Getenv(EnvDir)
	if dir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			return nil, fmt.Errorf("can't find the cache directory, set %s: %w", EnvDir, err)
		}

		dir = filepath.Join(base, "cci-lint", "results")
	} else if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("%s must be an absolute path, got %q", EnvDir, dir)
	}

	return &Store{dir: filepath.Clean(dir), log: log}, nil
}

// Dir returns the directory, which may not exist yet.
func (s *Store) Dir() string { return s.dir }

// Stats returns how many results Get has found and not found.
func (s *Store) Stats() (hits, misses int64) {
	if s == nil {
		return 0, 0
	}

	return s.hits.Load(), s.misses.Load()
}

func (s *Store) path(k Key) string {
	name := k.String()
	return filepath.Join(s.dir, name[:2], name)
}

// Get fills v, a pointer, and reports whether the result is there. A damaged one is not.
func (s *Store) Get(k Key, v any) bool {
	if s == nil {
		return false
	}

	if err := s.read(s.path(k), v); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			s.log.Debugf("cache: %v", err)
		}

		s.misses.Add(1)

		return false
	}

	s.hits.Add(1)

	return true
}

func (*Store) read(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if fi, err := f.Stat(); err == nil && time.Since(fi.ModTime()) > touchAfter {
		now := time.Now()
		_ = os.Chtimes(path, now, now)
	}

	zr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	if err := gob.NewDecoder(zr).Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	// To the end, where the checksum is.
	if _, err := io.Copy(io.Discard, zr); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	return nil
}

// Put keeps v. A failure, such as a full disk, only costs time in the next run: it is logged once.
func (s *Store) Put(k Key, v any) {
	if s == nil || s.failed.Load() {
		return
	}

	if err := s.write(s.path(k), v); err != nil && !s.failed.Swap(true) {
		s.log.Warnf("results are not cached: %v", err)
	}
}

func (s *Store) write(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(path), "tmp-")
	if err != nil {
		return err
	}

	zw, _ := gzip.NewWriterLevel(f, gzip.BestSpeed)
	err = errors.Join(gob.NewEncoder(zw).Encode(v), zw.Close(), f.Close())

	if err == nil {
		err = os.Rename(f.Name(), path)
	}

	if err != nil {
		_ = os.Remove(f.Name())

		// On Windows a file that another process reads can't be replaced. It has the same content.
		if _, statErr := os.Stat(path); statErr == nil {
			return nil
		}
	}

	return err
}

var (
	groupName  = regexp.MustCompile(`^[0-9a-f]{2}$`)
	resultName = regexp.MustCompile(`^([0-9a-f]{64}|tmp-[0-9]+)$`)
)

// each calls fn for the files of the cache, and for nothing else that may be in the directory.
func (s *Store) each(fn func(path string, fi fs.FileInfo) error) error {
	groups, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	for _, g := range groups {
		if !g.IsDir() || !groupName.MatchString(g.Name()) {
			continue
		}

		dir := filepath.Join(s.dir, g.Name())

		files, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}

		for _, f := range files {
			if !resultName.MatchString(f.Name()) {
				continue
			}

			fi, err := f.Info()
			if err != nil || !fi.Mode().IsRegular() {
				continue // deleted by another process
			}

			if err := fn(filepath.Join(dir, f.Name()), fi); err != nil {
				return err
			}
		}
	}

	return nil
}

// Status is how much the cache holds.
type Status struct {
	Results int
	Size    int64
}

// Status counts the results.
func (s *Store) Status() (Status, error) {
	var res Status

	err := s.each(func(_ string, fi fs.FileInfo) error {
		res.Results++
		res.Size += fi.Size()

		return nil
	})

	return res, err
}

// Clean deletes all results. Files that are not of the cache stay.
func (s *Store) Clean() error {
	err := s.each(func(path string, _ fs.FileInfo) error { return remove(path) })
	if err != nil {
		return err
	}

	if err := remove(filepath.Join(s.dir, trimName)); err != nil {
		return err
	}

	groups, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	for _, g := range groups {
		if g.IsDir() && groupName.MatchString(g.Name()) {
			_ = os.Remove(filepath.Join(s.dir, g.Name())) // only if it is empty
		}
	}

	_ = os.Remove(s.dir)

	return err
}

func remove(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return nil
}

// Trim deletes results that no run has used for MaxAge. It does nothing if that was done lately.
func (s *Store) Trim() {
	if s == nil {
		return
	}

	marker := filepath.Join(s.dir, trimName)
	if fi, err := os.Stat(marker); err == nil && time.Since(fi.ModTime()) < trimEvery {
		return
	}

	if _, err := os.Stat(s.dir); err != nil {
		return
	}

	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		s.log.Debugf("cache: %v", err)
		return
	}

	now := time.Now()
	_ = os.Chtimes(marker, now, now) // writing nothing to an empty file may keep its time

	err := s.each(func(path string, fi fs.FileInfo) error {
		if time.Since(fi.ModTime()) > MaxAge {
			return remove(path)
		}

		return nil
	})
	if err != nil {
		s.log.Debugf("cache: %v", err)
	}
}
