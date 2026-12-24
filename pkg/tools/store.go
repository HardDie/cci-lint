package tools

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/HardDie/cci-lint/pkg/logutils"
)

const (
	// EnvDir names the variable that replaces the default directory of the cache.
	EnvDir = "CCI_LINT_TOOLS_DIR"
	// EnvMirror names the variable with the URL that replaces the scheme and host of downloads.
	EnvMirror = "CCI_LINT_TOOLS_MIRROR"
)

const (
	// markerName is a file in the directory of a release. It is written last and tells what was
	// installed there, see marker.
	markerName = ".installed"
	// tempName is a directory of the cache where releases are put together.
	tempName = ".tmp"
)

const windows = "windows"

// Store is the cache of installed tools: a directory with <tool>/<release>/<os>-<arch>/.
//
// Any number of processes may use one cache at the same time.
type Store struct {
	// OnDownload, if set, is called before each download.
	OnDownload func(f File)

	dir    string
	mirror string
	log    logutils.Log
	client *http.Client

	backoff time.Duration // before the first retry of a download, doubled for each next one
	stall   time.Duration // a download without any data for so long is broken
	unpack  int64         // limit for the unpacked size of a build
}

// OpenStore returns the cache of the user, or the one set in the environment.
// It touches no files: the directory may not exist yet.
func OpenStore(log logutils.Log) (*Store, error) {
	dir, err := storeDir()
	if err != nil {
		return nil, err
	}

	return &Store{
		dir:     dir,
		mirror:  os.Getenv(EnvMirror), // checked when it is needed
		log:     log,
		client:  newClient(),
		backoff: time.Second,
		stall:   time.Minute,
		unpack:  1 << 30,
	}, nil
}

func storeDir() (string, error) {
	if dir := os.Getenv(EnvDir); dir != "" {
		// As with GOCACHE: a cache that depends on the current directory is a mistake.
		if !filepath.IsAbs(dir) {
			return "", fmt.Errorf("%s must be an absolute path, got %q", EnvDir, dir)
		}

		return filepath.Clean(dir), nil
	}

	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("can't find the cache directory, set %s: %w", EnvDir, err)
	}

	return filepath.Join(dir, "cci-lint", "tools"), nil
}

// Dir returns the directory of the cache, which may not exist yet.
func (s *Store) Dir() string {
	return s.dir
}

// ReleaseDir returns the directory of a release, installed or not.
// It names the platform: a container or an emulated process may share the cache.
func (s *Store) ReleaseDir(tool, release string) string {
	return filepath.Join(s.dir, tool, release, runtime.GOOS+"-"+runtime.GOARCH)
}

// Lookup returns the path of the program of a build and whether the build is installed.
//
// It is cheap enough for every run: it reads one small file and hashes nothing.
func (s *Store) Lookup(tool, release string, b Build) (bin string, installed bool) {
	dir := s.ReleaseDir(tool, release)
	bin = filepath.Join(dir, filepath.FromSlash(b.Bin))

	// A release appears in one step, so the marker vouches for all of it. The rest of the checks
	// finds what may happen later: a crash of the system, or a copy that lost permissions.
	if data, err := os.ReadFile(filepath.Join(dir, markerName)); err != nil || string(data) != marker(b) {
		return bin, false
	}

	for _, f := range b.Files {
		if f.Archive != "" {
			continue
		}

		fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f.Path)))
		if err != nil || fi.Size() != f.Size {
			return bin, false
		}
	}

	fi, err := os.Stat(bin)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
		return bin, false
	}

	return bin, runtime.GOOS == windows || fi.Mode()&0o111 != 0
}

// marker describes the content of a build. It tells when the manifest has another build
// for the same release.
func marker(b Build) string {
	var sb strings.Builder

	for _, f := range b.Files {
		fmt.Fprintf(&sb, "%s %q %q\n", f.SHA512, f.Archive, f.Path)
	}

	return sb.String()
}
