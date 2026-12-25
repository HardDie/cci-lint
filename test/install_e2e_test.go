//go:build e2e

package test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// releaseServer plays the release page of GitHub with the release v1.2.3, the latest one.
// Its program is a shell script.
func releaseServer(t *testing.T, sum func(archive []byte) string) string {
	t.Helper()

	name := fmt.Sprintf("cci-lint-1.2.3-%s-%s", runtime.GOOS, runtime.GOARCH)
	program := []byte("#!/bin/sh\necho cci-lint has version v1.2.3 built with fake\n")

	var archive bytes.Buffer

	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: name + "/cci-lint", Mode: 0o755, Size: int64(len(program))}))
	_, err := tw.Write(program)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	mux := http.NewServeMux()
	mux.Handle("/latest", http.RedirectHandler("/tag/v1.2.3", http.StatusFound))
	mux.HandleFunc("/tag/v1.2.3", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("/download/v1.2.3/"+name+".tar.gz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(archive.Bytes())
	})
	mux.HandleFunc("/download/v1.2.3/SHA256SUMS", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  other.tar.gz\n%s  %s.tar.gz\n", sum(nil), sum(archive.Bytes()), name)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server.URL
}

func realSum(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// install runs install.sh in dir.
func install(t *testing.T, dir, url string, args ...string) (string, error) {
	t.Helper()

	script, err := filepath.Abs("../install.sh")
	require.NoError(t, err)

	cmd := exec.Command("sh", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CCI_LINT_RELEASES_URL="+url)
	out, err := cmd.CombinedOutput()

	return string(out), err
}

func TestInstallScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake program is a shell script")
	}

	url := releaseServer(t, realSum)

	for name, args := range map[string][]string{
		"latest":        {"-b", "to here"},
		"version":       {"-b", "to here", "v1.2.3"},
		"without the v": {"-b", "to here", "1.2.3"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()

			out, err := install(t, dir, url, args...)
			require.NoError(t, err, out)
			assert.Contains(t, out, "Downloading cci-lint v1.2.3 for "+runtime.GOOS+"-"+runtime.GOARCH)

			got, err := exec.Command(filepath.Join(dir, "to here", "cci-lint")).Output()
			require.NoError(t, err)
			assert.Equal(t, "cci-lint has version v1.2.3 built with fake\n", string(got))

			entries, err := os.ReadDir(filepath.Join(dir, "to here"))
			require.NoError(t, err)
			assert.Len(t, entries, 1, "no temporary files stay")
		})
	}

	t.Run("no such version", func(t *testing.T) {
		out, err := install(t, t.TempDir(), url, "v9.9.9")
		require.Error(t, err)
		assert.Contains(t, out, "can't download "+url+"/download/v9.9.9/")
	})
}

func TestInstallScript_Mismatch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake program is a shell script")
	}

	url := releaseServer(t, func([]byte) string { return realSum([]byte("another file")) })
	dir := t.TempDir()

	out, err := install(t, dir, url)
	require.Error(t, err)
	assert.Contains(t, out, "checksum mismatch")
	assert.NoFileExists(t, filepath.Join(dir, "bin", "cci-lint"))
}
