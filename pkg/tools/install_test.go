package tools

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/logutils"
)

// server serves files and counts requests.
type server struct {
	*httptest.Server

	files    map[string][]byte
	requests atomic.Int32
}

func newServer(t *testing.T, files map[string][]byte) *server {
	t.Helper()

	s := &server{files: files}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)

		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}

		_, _ = w.Write(data)
	}))
	t.Cleanup(s.Close)

	return s
}

// file returns the manifest entry of a served file.
func (s *server) file(path, archive, dst string) File {
	return newFile(s.URL+path, s.files[path], archive, dst)
}

func newFile(url string, data []byte, archive, dst string) File {
	sum := sha512.Sum512(data)

	return File{URL: url, SHA512: hex.EncodeToString(sum[:]), Size: int64(len(data)), Archive: archive, Path: dst}
}

// newStore returns a store in a temp directory that doesn't wait long.
func newStore(t *testing.T) *Store {
	t.Helper()
	t.Setenv(EnvDir, filepath.Join(t.TempDir(), "tools"))
	t.Setenv(EnvMirror, "")

	return openStore(t)
}

func openStore(t *testing.T) *Store {
	t.Helper()

	s, err := OpenStore(logutils.NewStderrLog(t.Output(), true))
	require.NoError(t, err)

	s.backoff = time.Millisecond

	return s
}

// tempItems lists what is left in the temp directory of the store.
func tempItems(t *testing.T, s *Store) []string {
	t.Helper()

	items, err := os.ReadDir(filepath.Join(s.dir, tempName))
	require.NoError(t, err)

	var res []string
	for _, it := range items {
		res = append(res, it.Name())
	}

	return res
}

func TestStore_Install(t *testing.T) {
	srv := newServer(t, map[string][]byte{
		"/tool":       []byte("program"),
		"/headers.gz": makeTarGz(t, []entry{{name: "lib/clang/21/include/a.h", body: "header"}}),
	})
	b := Build{Bin: "bin/tool", Files: []File{
		srv.file("/headers.gz", archiveTarGz, "."),
		srv.file("/tool", "", "bin/tool"),
	}}

	s := newStore(t)

	var urls []string

	s.OnDownload = func(f File) { urls = append(urls, f.URL) }

	bin, err := s.Install(t.Context(), "clang-tidy", "21.1.8-4", b)
	require.NoError(t, err)

	dir := s.ReleaseDir("clang-tidy", "21.1.8-4")
	assert.Equal(t, filepath.Join(dir, "bin", "tool"), bin)
	assert.Equal(t, []string{srv.URL + "/headers.gz", srv.URL + "/tool"}, urls)

	data, err := os.ReadFile(bin)
	require.NoError(t, err)
	assert.Equal(t, "program", string(data))

	data, err = os.ReadFile(filepath.Join(dir, "lib", "clang", "21", "include", "a.h"))
	require.NoError(t, err)
	assert.Equal(t, "header", string(data))

	if runtime.GOOS != windows {
		fi, err := os.Stat(bin)
		require.NoError(t, err)
		assert.NotZero(t, fi.Mode()&0o100)
	}

	assert.Empty(t, tempItems(t, s))

	// The second time needs no network.
	srv.Close()

	_, err = s.Install(t.Context(), "clang-tidy", "21.1.8-4", b)
	require.NoError(t, err)
	assert.Len(t, urls, 2)
}

func TestStore_Install_Mismatch(t *testing.T) {
	const other = "PROGRAM" // of the same size

	tests := []struct {
		name string
		body string
		got  string
	}{
		{"other content", other, newFile("", []byte(other), "", "").SHA512},
		{"shorter", "prog", newFile("", []byte("prog"), "", "").SHA512},
		{"larger", "program and more", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newServer(t, map[string][]byte{"/good": []byte("good"), "/tool": []byte(tt.body)})
			tool := newFile(srv.URL+"/tool", []byte("program"), "", "bin/tool")
			s := newStore(t)

			// The first file is fine, but nothing is installed.
			_, err := s.Install(t.Context(), "t", "1", Build{Bin: "bin/tool", Files: []File{
				srv.file("/good", "", "good"), tool,
			}})

			var mismatch *MismatchError
			require.ErrorAs(t, err, &mismatch)
			assert.Equal(t, MismatchError{URL: tool.URL, Want: tool.SHA512, Got: tt.got, Size: 7}, *mismatch)
			require.ErrorContains(t, err, tool.URL)
			require.ErrorContains(t, err, tool.SHA512)
			require.ErrorContains(t, err, tt.got)

			assert.EqualValues(t, 2, srv.requests.Load(), "no retries")
			assert.NoDirExists(t, s.ReleaseDir("t", "1"))
			assert.Empty(t, tempItems(t, s))
		})
	}
}

func TestStore_Install_BadBuild(t *testing.T) {
	srv := newServer(t, map[string][]byte{
		"/tool":   []byte("program"),
		"/marker": makeTarGz(t, []entry{{name: markerName, body: "forged"}}),
		"/bin":    makeTarGz(t, []entry{{name: "bin/tool", body: "other"}}),
	})
	tool := srv.file("/tool", "", "bin/tool")

	tests := []struct {
		name  string
		build Build
	}{
		{"no program", Build{Bin: "bin/other", Files: []File{tool}}},
		{"program is a directory", Build{Bin: "bin", Files: []File{tool}}},
		{"program outside", Build{Bin: "../tool", Files: []File{tool}}},
		{"path outside", Build{Bin: "bin/tool", Files: []File{srv.file("/tool", "", "../tool")}}},
		{"archive outside", Build{Bin: "bin/tool", Files: []File{tool, srv.file("/bin", archiveTarGz, "..")}}},
		{"unknown archive", Build{Bin: "bin/tool", Files: []File{srv.file("/tool", "rar", ".")}}},
		{"archive with the marker", Build{Bin: "bin/tool", Files: []File{tool, srv.file("/marker", archiveTarGz, ".")}}},
		{"archive replaces a file", Build{Bin: "bin/tool", Files: []File{srv.file("/bin", archiveTarGz, "."), tool}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStore(t)

			_, err := s.Install(t.Context(), "t", "1", tt.build)
			require.Error(t, err)
			assert.NoDirExists(t, s.ReleaseDir("t", "1"))
			assert.Empty(t, tempItems(t, s))
		})
	}
}

func TestStore_Install_Cancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("pro"))
		_ = http.NewResponseController(w).Flush()

		cancel()
		<-r.Context().Done()
	}))
	defer srv.Close()

	s := newStore(t)

	_, err := s.Install(ctx, "t", "1", Build{Bin: "tool", Files: []File{newFile(srv.URL, []byte("program"), "", "tool")}})
	require.ErrorIs(t, err, context.Canceled)
	assert.NoDirExists(t, s.ReleaseDir("t", "1"))
	assert.Empty(t, tempItems(t, s))
}

func TestStore_Install_Concurrent(t *testing.T) {
	srv := newServer(t, map[string][]byte{"/tool": []byte(strings.Repeat("program", 10000))})
	b := Build{Bin: "tool", Files: []File{srv.file("/tool", "", "tool")}}

	for _, name := range []string{"new", "broken"} {
		t.Run(name, func(t *testing.T) {
			first := newStore(t)

			if name == "broken" {
				require.NoError(t, os.MkdirAll(filepath.Join(first.ReleaseDir("t", "1"), "leftover"), 0o755))
			}

			var wg sync.WaitGroup

			for range 8 {
				s := openStore(t) // as another process would

				wg.Go(func() {
					_, err := s.Install(t.Context(), "t", "1", b)
					assert.NoError(t, err)
				})
			}

			wg.Wait()

			_, ok := first.Lookup("t", "1", b)
			assert.True(t, ok)
			assert.NoDirExists(t, filepath.Join(first.ReleaseDir("t", "1"), "leftover"))
			assert.Empty(t, tempItems(t, first))
		})
	}
}

func TestStore_Install_Leftovers(t *testing.T) {
	srv := newServer(t, map[string][]byte{"/tool": []byte("program")})
	s := newStore(t)
	temp := filepath.Join(s.dir, tempName)

	for _, name := range []string{"t-old", "t-new"} {
		require.NoError(t, os.MkdirAll(filepath.Join(temp, name, "release"), 0o755))
	}

	old := time.Now().Add(-2 * staleAge)
	require.NoError(t, os.Chtimes(filepath.Join(temp, "t-old"), old, old))

	_, err := s.Install(t.Context(), "t", "1", Build{Bin: "tool", Files: []File{srv.file("/tool", "", "tool")}})
	require.NoError(t, err)

	// The new one may belong to a running process.
	assert.Equal(t, []string{"t-new"}, tempItems(t, s))
}
