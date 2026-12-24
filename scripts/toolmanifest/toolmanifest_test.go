package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/tools"
)

const (
	llvmRepo     = "cpp-linter/clang-tools-static-binaries"
	cppcheckRepo = "HardDie/cci-lint-tools"
)

// fakeGitHub serves releases by repo, and SHA512SUMS by URL path.
type fakeGitHub struct {
	releases map[string][]release
	sums     map[string]string
}

// add publishes a release. The size of an asset is the length of its name.
func (f *fakeGitHub) add(repo, tag string, names ...string) {
	var sums strings.Builder

	rel := release{Tag: tag}

	for _, name := range names {
		fmt.Fprintf(&sums, "%s  %s\n", fakeSum(name), name)
		rel.Assets = append(rel.Assets, asset{Name: name, Size: int64(len(name))})
	}

	digest := sha256.Sum256([]byte(sums.String()))
	rel.Assets = append(rel.Assets, asset{Name: sumsName, Size: 1, Digest: "sha256:" + hex.EncodeToString(digest[:])})

	f.releases[repo] = append(f.releases[repo], rel)
	f.sums["/"+repo+"/releases/download/"+tag+"/"+sumsName] = sums.String()
}

func fakeSum(name string) string {
	sum := sha512.Sum512([]byte(name))
	return hex.EncodeToString(sum[:])
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The token is for the API only.
	if (r.Header.Get("Authorization") == "Bearer secret") != strings.HasPrefix(r.URL.Path, "/repos/") {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if sums, ok := f.sums[r.URL.Path]; ok {
		fmt.Fprint(w, sums)
		return
	}

	if strings.Contains(r.URL.Path, "/attestations/sha256:") {
		fmt.Fprint(w, `{"attestations":[{"bundle":{"n":1}}]}`)
		return
	}

	rels, ok := f.releases[strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/repos/"), "/releases")]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// One release per page.
	var page int
	_, _ = fmt.Sscan(r.URL.Query().Get("page"), &page)

	res := []release{}
	if page <= len(rels) {
		res = rels[page-1 : page]
	}

	_ = json.NewEncoder(w).Encode(res)
}

// redirect sends every request to the test server.
type redirect struct{ host string }

func (r redirect) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host = "http", r.host

	return http.DefaultTransport.RoundTrip(req)
}

func newUpdater(t *testing.T, f *fakeGitHub) (*updater, *bytes.Buffer) {
	t.Helper()

	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	log := &bytes.Buffer{}

	return &updater{gh: &github{client: &http.Client{Transport: redirect{u.Host}}, token: "secret"}, log: log}, log
}

func llvmAssets(major string) []string {
	names := []string{"clang-resource-headers-" + major + ".tar.gz"}

	for _, tool := range []string{"clang-format", "clang-include-cleaner", "clang-tidy"} {
		for _, p := range []string{
			"linux-amd64", "linux-arm64", "macos-amd64", "macos-arm64", "windows-amd64.exe", "windows-arm64.exe",
		} {
			names = append(names, tool+"-"+major+"_"+p)
		}
	}

	return names
}

func newFake() *fakeGitHub {
	f := &fakeGitHub{releases: map[string][]release{}, sums: map[string]string{}}
	f.add(llvmRepo, "llvm-20.1.8-4", llvmAssets("20")...)
	f.add(llvmRepo, "llvm-22.1.8-6", llvmAssets("22")...)
	f.add(llvmRepo, "llvm-23.1.8", llvmAssets("23")...)
	f.add(llvmRepo, "llvm-21.1.8-4", llvmAssets("21")...)
	f.add(cppcheckRepo, "cppcheck-2.9.0", "cppcheck-2.9.0_linux-amd64.tar.gz")

	return f
}

func without(names []string, drop string) []string {
	return slices.DeleteFunc(names, func(n string) bool { return n == drop })
}

func TestManifest(t *testing.T) {
	u, _ := newUpdater(t, newFake())

	m, err := u.manifest(context.Background(), sources)
	require.NoError(t, err)

	for _, name := range []string{"clang-format", "clang-include-cleaner", "clang-tidy"} {
		var got []string

		for _, v := range m.Tools[name].Versions {
			got = append(got, v.Version+" "+v.Release)
			assert.Len(t, v.Builds, 6)
		}

		assert.Equal(t, []string{"23.1.8 23.1.8", "22.1.8 22.1.8-6", "21.1.8 21.1.8-4"}, got)
	}

	const base = "https://github.com/" + llvmRepo + "/releases/download/llvm-22.1.8-6/"

	assert.Equal(t, tools.Build{
		Bin: "bin/clang-tidy.exe",
		Files: []tools.File{
			{
				URL:    base + "clang-tidy-22_windows-arm64.exe",
				SHA512: fakeSum("clang-tidy-22_windows-arm64.exe"),
				Size:   31,
				Path:   "bin/clang-tidy.exe",
			},
			{
				URL:     base + "clang-resource-headers-22.tar.gz",
				SHA512:  fakeSum("clang-resource-headers-22.tar.gz"),
				Size:    32,
				Archive: "tar.gz",
				Path:    ".",
			},
		},
	}, m.Tools["clang-tidy"].Versions[1].Builds["windows/arm64"])

	assert.Len(t, m.Tools["clang-format"].Versions[0].Builds["darwin/arm64"].Files, 1)
}

func TestManifest_Cppcheck(t *testing.T) {
	f := newFake()
	f.add(cppcheckRepo, "cppcheck-2.19.0-2", "cppcheck-2.19.0_linux-amd64.tar.gz", "cppcheck-2.19.0_windows-amd64.zip")
	u, log := newUpdater(t, f)

	m, err := u.manifest(context.Background(), sources)
	require.NoError(t, err)

	const base = "https://github.com/" + cppcheckRepo + "/releases/download/cppcheck-2.19.0-2/"

	assert.Equal(t, []tools.Version{{
		Version: "2.19.0",
		Release: "2.19.0-2",
		Builds: map[string]tools.Build{
			"linux/amd64": {Bin: "bin/cppcheck", Files: []tools.File{{
				URL:    base + "cppcheck-2.19.0_linux-amd64.tar.gz",
				SHA512: fakeSum("cppcheck-2.19.0_linux-amd64.tar.gz"), Size: 34, Archive: "tar.gz", Path: ".",
			}}},
			"windows/amd64": {Bin: "bin/cppcheck.exe", Files: []tools.File{{
				URL:    base + "cppcheck-2.19.0_windows-amd64.zip",
				SHA512: fakeSum("cppcheck-2.19.0_windows-amd64.zip"), Size: 33, Archive: "zip", Path: ".",
			}}},
		},
	}}, m.Tools["cppcheck"].Versions)
	assert.Contains(t, log.String(), "cppcheck: no build for darwin/arm64, cppcheck-2.19.0_macos-arm64.tar.gz is missing")
}

func TestManifest_MissingPlatform(t *testing.T) {
	f := newFake()
	f.add(llvmRepo, "llvm-23.1.9", without(llvmAssets("23"), "clang-tidy-23_windows-arm64.exe")...)
	u, _ := newUpdater(t, f)

	m, err := u.manifest(context.Background(), sources)
	require.NoError(t, err)

	v := m.Tools["clang-tidy"].Versions[0]
	assert.Equal(t, "23.1.9", v.Version)
	assert.Len(t, v.Builds, 5)
	assert.NotContains(t, v.Builds, "windows/arm64")
	assert.Len(t, m.Tools["clang-format"].Versions[0].Builds, 6)
}

func TestManifest_Errors(t *testing.T) {
	const sumsPath = "/" + llvmRepo + "/releases/download/llvm-23.1.8/" + sumsName

	tests := []struct {
		name   string
		change func(f *fakeGitHub)
		err    string
	}{
		{
			name:   "repo is missing",
			change: func(f *fakeGitHub) { delete(f.releases, llvmRepo) },
			err:    "404 Not Found",
		},
		{
			name:   "repo has no releases",
			change: func(f *fakeGitHub) { f.releases[llvmRepo] = nil },
			err:    "no releases tagged llvm-<version>",
		},
		{
			name:   "sums do not match the digest",
			change: func(f *fakeGitHub) { f.sums[sumsPath] += "\n" },
			err:    "llvm-23.1.8: SHA512SUMS has digest sha256:",
		},
		{
			name:   "no sums",
			change: func(f *fakeGitHub) { f.releases[llvmRepo] = append(f.releases[llvmRepo], release{Tag: "llvm-24.1.0"}) },
			err:    "llvm-24.1.0: no SHA512SUMS",
		},
		{
			name: "asset is not in the sums",
			change: func(f *fakeGitHub) {
				f.add(llvmRepo, "llvm-24.1.0")
				rel := &f.releases[llvmRepo][len(f.releases[llvmRepo])-1]
				rel.Assets = append(rel.Assets, asset{Name: "clang-format-24_linux-amd64", Size: 1})
			},
			err: "clang-format-24_linux-amd64 has no SHA-512 or no size",
		},
		{
			name:   "no headers",
			change: func(f *fakeGitHub) { f.add(llvmRepo, "llvm-24.1.0", llvmAssets("24")[1:]...) },
			err:    "llvm-24.1.0: no builds of clang-include-cleaner",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFake()
			tt.change(f)
			u, _ := newUpdater(t, f)

			_, err := u.manifest(context.Background(), sources)
			require.ErrorContains(t, err, tt.err)
		})
	}
}

func TestManifest_Provenance(t *testing.T) {
	u, _ := newUpdater(t, newFake())

	calls := map[string]int{} // by repo
	content := map[string]string{llvmRepo: "clang-tidy", cppcheckRepo: "cppcheck"}
	u.attest = func(_ context.Context, repo string, data []byte, bundles []json.RawMessage) error {
		calls[repo]++

		assert.Contains(t, string(data), content[repo])
		assert.Equal(t, []json.RawMessage{json.RawMessage(`{"n":1}`)}, bundles)

		return nil
	}

	_, err := u.manifest(context.Background(), sources)
	require.NoError(t, err)
	assert.Equal(t, map[string]int{llvmRepo: 3, cppcheckRepo: 1}, calls)

	u.attest = func(context.Context, string, []byte, []json.RawMessage) error { return errors.New("forged") }
	_, err = u.manifest(context.Background(), sources)
	require.ErrorContains(t, err, "provenance of SHA512SUMS: forged")
}

func TestGHAttest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake gh is a shell script")
	}

	gh := filepath.Join(t.TempDir(), "gh")
	script := "#!/bin/sh\n" +
		`[ "$1 $2 $4 $5 $6" = "attestation verify --repo o/r --bundle" ] || exit 2` + "\n" +
		`[ "$(cat "$3")" = good ] && [ "$(cat "$7")" = '{"n":1}' ] || { echo forged; exit 1; }` + "\n"
	require.NoError(t, os.WriteFile(gh, []byte(script), 0o700))

	bundles := []json.RawMessage{json.RawMessage(`{"n":1}`)}

	require.NoError(t, ghAttest(gh)(context.Background(), "o/r", []byte("good"), bundles))
	require.ErrorContains(t, ghAttest(gh)(context.Background(), "o/r", []byte("bad"), bundles), "forged")
}

func TestNewestPerMajor(t *testing.T) {
	var rels []release
	for _, tag := range []string{
		"llvm-9.0.0", "llvm-21.1.8-4", "llvm-22.1.8-9", "llvm-22.1.8-10", "llvm-22.1.10", "llvm-20.1.8", "llvm-23.1.8",
		"llvm-24", "llvm-24.1.0-rc1", "master-69be5937", "2026.09.01-5fb8802d", "cppcheck-25.0.0",
	} {
		rels = append(rels, release{Tag: tag})
	}

	rels = append(rels, release{Tag: "llvm-25.1.0", Draft: true}, release{Tag: "llvm-26.1.0", Prerelease: true})

	var got []string
	for _, r := range newestPerMajor(rels, "llvm-") {
		got = append(got, r.name)
	}

	assert.Equal(t, []string{"23.1.8", "22.1.10", "21.1.8-4"}, got)

	got = nil
	for _, r := range newestPerMajor([]release{{Tag: "v-1.0-9"}, {Tag: "v-1.0-10"}}, "v-") {
		got = append(got, r.name)
	}

	assert.Equal(t, []string{"1.0-10"}, got)
}

func TestParseSums(t *testing.T) {
	a, b := fakeSum("a"), fakeSum("b")

	got, err := parseSums(a + "  a\n" + b + " *b\r\n")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"a": a, "b": b}, got)

	for _, bad := range []string{"\n", "abc  a\n", a + "\n", a + "  a\n" + b + "  a\n"} {
		_, err := parseSums(bad)
		require.Error(t, err, "%q", bad)
	}
}

// The checked-in manifest must be exactly what this program writes.
func TestCheckedInManifestIsCanonical(t *testing.T) {
	want, err := os.ReadFile("../../pkg/tools/manifest.json")
	require.NoError(t, err)

	m, err := tools.LoadManifest()
	require.NoError(t, err)

	got, err := encode(m)
	require.NoError(t, err)
	assert.Equal(t, string(want), string(got))
}
