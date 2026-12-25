package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionRE(t *testing.T) {
	for _, v := range []string{"v0.1.0", "v1.20.3", "v1.0.0-rc.1", snapshotVersion} {
		assert.Regexp(t, versionRE, v)
	}

	for _, v := range []string{"", "0.1.0", "v1", "v1.2", "v01.2.3", "v1.2.3+x", "v1.2.3 ", "v1.2.3-", "v1.2.3;id"} {
		assert.NotRegexp(t, versionRE, v)
	}
}

func TestPack(t *testing.T) {
	date := time.Date(2026, 1, 2, 3, 4, 6, 0, time.UTC)
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	require.NoError(t, os.WriteFile(src, []byte("program"), 0o600))

	files := []packed{{name: "a.exe", path: src, mode: 0o755}, {name: "b.txt", data: []byte("text"), mode: 0o644}}

	for _, name := range []string{"x.zip", "x.tar.gz"} {
		t.Run(name, func(t *testing.T) {
			first, second := filepath.Join(dir, name), filepath.Join(dir, "again-"+name)
			require.NoError(t, pack(first, "top", files, date))
			require.NoError(t, pack(second, "top", files, date))

			got, err := unpack(first)
			require.NoError(t, err)
			assert.Equal(t, map[string][]byte{"top/a.exe": []byte("program"), "top/b.txt": []byte("text")}, got)

			a, err := os.ReadFile(first)
			require.NoError(t, err)
			b, err := os.ReadFile(second)
			require.NoError(t, err)
			assert.Equal(t, a, b, "the archive must be reproducible")
		})
	}

	broken := filepath.Join(dir, "broken.zip")
	require.Error(t, pack(broken, "top", []packed{{name: "a", path: filepath.Join(dir, "none")}}, date))
	assert.NoFileExists(t, broken)
}

func TestThirdPartyLicenses(t *testing.T) {
	t.Chdir(filepath.Join("..", ".."))

	for goos, want := range map[string]string{
		"darwin": "", "linux": "Rich Felker", "windows": "Lockless Inc.",
	} {
		t.Run(goos, func(t *testing.T) {
			text, err := thirdPartyLicenses(t.Context(), target{goos, "amd64"})
			require.NoError(t, err)

			// Names of modules, and words from the texts.
			for _, s := range []string{
				"The Go standard library", "The Go Authors", "github.com/tree-sitter/go-tree-sitter v",
				"github.com/spf13/cobra v", "Apache License", "Max Brunsfeld", want,
			} {
				assert.Contains(t, string(text), s)
			}

			assert.NotContains(t, string(text), "testify", "only what is linked")
		})
	}
}

func TestChecksumsAndPackages(t *testing.T) {
	const version = "v1.2.3"

	dist, root := t.TempDir(), t.TempDir()

	require.ErrorIs(t, writeChecksums(dist, version), os.ErrNotExist, "an archive is missing")

	for _, tg := range targets {
		require.NoError(t, os.WriteFile(filepath.Join(dist, tg.archive(version)), []byte(tg.String()), 0o600))
	}

	require.NoError(t, writeChecksums(dist, version))
	require.NoError(t, writePackages(dist, version, root))

	for golden, path := range map[string]string{"formula.rb": formulaPath, "scoop.json": manifestPath} {
		got, err := os.ReadFile(filepath.Join(root, path))
		require.NoError(t, err)

		golden = filepath.Join("testdata", golden)
		if os.Getenv("UPDATE_GOLDEN") != "" {
			require.NoError(t, os.WriteFile(golden, got, 0o600))
		}

		want, err := os.ReadFile(golden)
		require.NoError(t, err)
		assert.Equal(t, string(want), string(got))
	}

	require.ErrorContains(t, writePackages(dist, "v1.2.4", root), "no line for cci-lint-1.2.4-")
}

func TestReadChecksums_Malformed(t *testing.T) {
	dist := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dist, checksumsFile), []byte("abc  file\n"), 0o600))

	_, err := readChecksums(dist)
	require.ErrorContains(t, err, "malformed line")
}

func TestCheckTag(t *testing.T) {
	root := t.TempDir()

	require.ErrorContains(t, checkTag(root, snapshotVersion), "snapshot")
	require.ErrorContains(t, checkTag(root, "v0.1.0"), "needs a license")
	require.NoError(t, checkTag(filepath.Join("..", ".."), "v0.1.0"))
}

func TestBuildArgs(t *testing.T) {
	linux := strings.Join(buildArgs(target{"linux", "arm64"}, "v1.2.3", "abc", "today", "out"), " ")
	assert.Contains(t, linux, "-X main.version=v1.2.3 -X main.commit=abc -X main.date=today")
	assert.Contains(t, linux, "-static")

	darwin := strings.Join(buildArgs(target{"darwin", "arm64"}, "v1.2.3", "abc", "today", "out"), " ")
	assert.NotContains(t, darwin, "-static")
}
