package cache

import (
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"os"
	"sync"
	"time"
)

// Files hashes files, each once: it must not outlive a run. It is safe for concurrent use.
type Files struct {
	mu    sync.Mutex
	files map[string]*hashedFile
}

type hashedFile struct {
	once sync.Once
	sum  string
	size int64
	mod  time.Time
	err  error
}

// NewFiles returns an empty Files.
func NewFiles() *Files { return &Files{files: map[string]*hashedFile{}} }

// Hash returns the hash of the content of path, or "" if there is no such file.
func (f *Files) Hash(path string) (string, error) {
	h := f.get(path)
	return h.sum, h.err
}

// Unchanged reports whether path looks as it did when Hash was called.
func (f *Files) Unchanged(path string) bool {
	h := f.get(path)
	if h.err != nil {
		return false
	}

	fi, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return h.sum == ""
	}

	return err == nil && h.sum != "" && fi.Size() == h.size && fi.ModTime().Equal(h.mod)
}

func (f *Files) get(path string) *hashedFile {
	f.mu.Lock()

	h := f.files[path]
	if h == nil {
		h = &hashedFile{}
		f.files[path] = h
	}

	f.mu.Unlock()

	h.once.Do(func() {
		if h.err = h.read(path); errors.Is(h.err, fs.ErrNotExist) {
			h.err = nil
		}
	})

	return h
}

func (h *hashedFile) read(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	fi, err := file.Stat() // before reading: a later change is seen by Unchanged
	if err != nil {
		return err
	}

	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return err
	}

	h.sum, h.size, h.mod = string(sum.Sum(nil)), fi.Size(), fi.ModTime()

	return nil
}
