package tools

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noBuilds lists the deliberate gaps, as "tool version platform".
var noBuilds = map[string]bool{}

func TestEmbeddedManifest(t *testing.T) {
	m, err := LoadManifest()
	require.NoError(t, err)

	platforms := []string{"darwin/amd64", "darwin/arm64", "linux/amd64", "linux/arm64", "windows/amd64", "windows/arm64"}
	sha512 := regexp.MustCompile(`^[0-9a-f]{128}$`)
	files := map[string]File{} // by URL
	urls := map[string]string{}

	for _, name := range []string{"clang-format", "clang-include-cleaner", "clang-tidy"} {
		assert.Len(t, m.Tools[name].Versions, 3, name)
	}

	assert.NotEmpty(t, m.Tools["cppcheck"].Versions)

	for name, tool := range m.Tools {
		lastMajor := 0

		for i, v := range tool.Versions {
			major := majorOf(t, v.Version)
			if i > 0 {
				assert.Less(t, major, lastMajor, "%s: newest first, one release per major", name)
			}

			lastMajor = major

			assert.True(t, v.Release == v.Version || strings.HasPrefix(v.Release, v.Version+"-"), "%s %s", name, v.Release)

			for _, p := range platforms {
				id := name + " " + v.Version + " " + p
				assert.NotEqual(t, noBuilds[id], v.Builds[p].Bin != "", id)
			}

			for p, b := range v.Builds {
				id := name + " " + v.Version + " " + p
				assert.Contains(t, platforms, p, id)
				assert.Equal(t, strings.HasPrefix(p, "windows/"), strings.HasSuffix(b.Bin, ".exe"), id)

				hasBin := false
				paths := map[string]bool{}

				for _, f := range b.Files {
					u, err := url.Parse(f.URL)
					require.NoError(t, err, id)
					assert.Equal(t, "https", u.Scheme, id)
					assert.Regexp(t, sha512, f.SHA512, id)
					assert.Positive(t, f.Size, id)
					assert.Contains(t, []string{"", "tar.gz", "zip"}, f.Archive, id)
					assert.False(t, paths[f.Path], "%s: %s is written twice", id, f.Path)

					paths[f.Path] = true
					hasBin = hasBin || f.Path == b.Bin

					// Builds may share a file, but it must be the same one.
					key := f
					key.Path = ""

					if prev, ok := files[f.URL]; ok {
						assert.Equal(t, prev, key, id)
					}

					if prev, ok := urls[f.SHA512]; ok {
						assert.Equal(t, prev, f.URL, "%s: two files with one hash", id)
					}

					files[f.URL] = key
					urls[f.SHA512] = f.URL
				}

				// The contents of an archive are not known here.
				onlyArchives := len(b.Files) > 0 && b.Files[0].Archive != ""
				assert.True(t, hasBin || onlyArchives, "%s: no file creates %s", id, b.Bin)
			}
		}
	}
}

func majorOf(t *testing.T, version string) int {
	t.Helper()
	require.Regexp(t, `^\d+(\.\d+)+$`, version)

	major := 0
	for _, c := range strings.Split(version, ".")[0] {
		major = major*10 + int(c-'0')
	}

	return major
}

func TestManifest_Version(t *testing.T) {
	m := &Manifest{Tools: map[string]Tool{
		"clang-tidy": {Versions: []Version{{Version: "23.1.8"}, {Version: "22.1.8"}, {Version: "2.1.0"}}},
		"cppcheck":   {},
	}}

	tests := []struct {
		name, tool, want string
		version          string
		err              string
	}{
		{name: "default", tool: "clang-tidy", version: "23.1.8"},
		{name: "major", tool: "clang-tidy", want: "22", version: "22.1.8"},
		{name: "major is not a text prefix", tool: "clang-tidy", want: "2", version: "2.1.0"},
		{name: "major and minor", tool: "clang-tidy", want: "22.1", version: "22.1.8"},
		{name: "full", tool: "clang-tidy", want: "22.1.8", version: "22.1.8"},
		{name: "unknown major", tool: "clang-tidy", want: "19", err: `clang-tidy has no managed version "19", available: 23.1.8, 22.1.8, 2.1.0`},
		{name: "unknown patch", tool: "clang-tidy", want: "23.1.7", err: `no managed version "23.1.7"`},
		{name: "no builds", tool: "cppcheck", err: "cppcheck has no managed builds yet"},
		{name: "unknown tool", tool: "gcc", err: `unknown tool "gcc", available: clang-tidy, cppcheck`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, err := m.Version(tt.tool, tt.want)
			if tt.err != "" {
				require.ErrorContains(t, err, tt.err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.version, v.Version)
		})
	}
}

func TestVersion_Build(t *testing.T) {
	v := Version{Version: "23.1.8", Builds: map[string]Build{
		"linux/arm64": {Bin: "bin/a"},
		"linux/amd64": {Bin: "bin/b"},
	}}

	b, err := v.Build("linux", "amd64")
	require.NoError(t, err)
	assert.Equal(t, "bin/b", b.Bin)

	_, err = v.Build("freebsd", "amd64")
	require.EqualError(t, err, "version 23.1.8 has no build for freebsd/amd64, available: linux/amd64, linux/arm64")
}
