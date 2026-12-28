//go:build e2e

// Package test holds end-to-end tests: they build the binary and run it on fixture projects.
package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite golden files")

var binary string

// userEnv is the environment before TestMain hides the tool cache of the user.
var userEnv []string

// envFakeTool has the output of the test binary when it plays a tool.
const envFakeTool = "CCI_LINT_FAKE_TOOL_OUTPUT"

// envBinary is the absolute path of a built cci-lint to test, such as the one of a release.
const envBinary = "CCI_LINT_E2E_BINARY"

func TestMain(m *testing.M) {
	// The test binary can play an external tool, so the tests need no real one.
	if out, ok := os.LookupEnv(envFakeTool); ok {
		fmt.Print(out)
		os.Exit(0)
	}

	if os.Getenv(envFakePlugin) != "" {
		if err := playPlugin(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		os.Exit(0)
	}

	flag.Parse()

	dir, err := os.MkdirTemp("", "cci-lint-e2e")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	binary = filepath.Join(dir, "cci-lint")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	// Also in userEnv: tests with the real tools need no results of the user either.
	_ = os.Setenv("CCI_LINT_CACHE_DIR", filepath.Join(dir, "results"))

	userEnv = os.Environ()

	// No test may touch the cache of the user or download from the internet:
	// nothing listens on the discard port.
	_ = os.Setenv("CCI_LINT_TOOLS_DIR", filepath.Join(dir, "tools"))
	_ = os.Setenv("CCI_LINT_TOOLS_MIRROR", "http://127.0.0.1:9")

	if release := os.Getenv(envBinary); release != "" {
		binary = release
	} else {
		build := exec.Command("go", "build", "-o", binary, "../cmd/cci-lint")
		build.Stdout, build.Stderr = os.Stdout, os.Stderr

		if err := build.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "build failed:", err)
			os.Exit(1)
		}
	}

	code := m.Run()

	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// copyProject copies testdata/projects/<name> into a temp dir, so no parent config is found.
func copyProject(t *testing.T, name string) string {
	t.Helper()

	src := filepath.Join("testdata", "projects", name)
	dst := t.TempDir()

	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		return os.WriteFile(target, data, 0o600)
	})
	require.NoError(t, err)

	return dst
}

type result struct {
	code   int
	stdout string
	stderr string
}

func cciLint(t *testing.T, dir string, args ...string) result {
	t.Helper()

	return runBinary(t, dir, nil, args...)
}

// runBinary runs cci-lint; a nil env means the environment of the test.
func runBinary(t *testing.T, dir string, env []string, args ...string) result {
	t.Helper()

	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	cmd.Env = env

	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut

	err := cmd.Run()

	code := 0

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code = exitErr.ExitCode()
	} else {
		require.NoError(t, err)
	}

	return result{code: code, stdout: normalize(out.String()), stderr: errOut.String()}
}

// normalize makes Windows output comparable with golden files.
func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if runtime.GOOS == "windows" {
		s = strings.ReplaceAll(s, `\\`, "/")
		s = strings.ReplaceAll(s, `\`, "/")
	}

	return s
}

func golden(t *testing.T, name, got string) {
	t.Helper()

	p := filepath.Join("testdata", "golden", name)
	if *update {
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(got), 0o600))

		return
	}

	want, err := os.ReadFile(p)
	require.NoError(t, err, "run with -update to create golden files")
	assert.Equal(t, normalize(string(want)), got)
}

func TestRun_Text(t *testing.T) {
	r := cciLint(t, copyProject(t, "basic"), "run")

	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "basic.text", r.stdout)
}

func TestRun_JSON(t *testing.T) {
	r := cciLint(t, copyProject(t, "basic"), "run", "--output.json.path=stdout")

	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "basic.json", r.stdout)
}

func TestRun_Subdir(t *testing.T) {
	r := cciLint(t, copyProject(t, "basic"), "run", "include/...")

	assert.Equal(t, 1, r.code, r.stderr)
	assert.Equal(t, "include/util.h:3:1: line is 81 characters long, max is 80 (line-length)\n"+
		"include/util.h:5:1: line is 90 characters long, max is 80 (line-length)\n", r.stdout)
}

func TestRun_Clean(t *testing.T) {
	r := cciLint(t, copyProject(t, "basic"), "run", "--no-config", "--default=none", "-E", "line-length")

	assert.Equal(t, 0, r.code, r.stderr)
	assert.Empty(t, r.stdout)
}

func TestRun_Selection(t *testing.T) {
	dir := copyProject(t, "selection")

	r := cciLint(t, dir, "run")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "selection.text", r.stdout)

	// Paths named on the command line are always linted.
	r = cciLint(t, dir, "run", "third_party", "src/parser.c")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "selection-named.text", r.stdout)
}

func TestRun_CompDB(t *testing.T) {
	dir := copyProject(t, "basic")
	db := filepath.Join(dir, "build", "compile_commands.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(db), 0o750))
	require.NoError(t, os.WriteFile(db, []byte(`[{"directory": "..", "file": "src/main.c", "command": "cc -c src/main.c"}]`), 0o600))

	// The database is found and changes nothing in the issues.
	r := cciLint(t, dir, "run", "-v")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Contains(t, r.stderr, filepath.Join("build", "compile_commands.json")+" (1 entries)")
	golden(t, "basic.text", r.stdout)

	config, err := os.ReadFile(filepath.Join(dir, ".cci-lint.yml"))
	require.NoError(t, err)

	config = append(config, "\nrun:\n  compile-commands: missing.json\n"...)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cci-lint.yml"), config, 0o600))

	r = cciLint(t, dir, "run")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "missing.json")
}

func TestRun_NoSources(t *testing.T) {
	r := cciLint(t, t.TempDir(), "run")

	assert.Equal(t, 5, r.code)
	assert.Contains(t, r.stderr, "no C/C++ source files")
}

func TestRun_InvalidConfig(t *testing.T) {
	dir := copyProject(t, "basic")
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cci-lint.yml"), []byte("version: \"1\"\nlinter: {}\n"), 0o600))

	r := cciLint(t, dir, "run")
	assert.Equal(t, 3, r.code)
	assert.Contains(t, r.stderr, "'linter' not allowed")

	r = cciLint(t, dir, "config", "verify")
	assert.Equal(t, 3, r.code)
}

func TestConfigVerify_Reference(t *testing.T) {
	r := cciLint(t, ".", "config", "verify", "-c", filepath.Join("..", ".cci-lint.reference.yml"))
	assert.Equal(t, 0, r.code, r.stderr)
}

func TestLinters(t *testing.T) {
	r := cciLint(t, t.TempDir(), "linters")

	assert.Equal(t, 0, r.code, r.stderr)
	golden(t, "linters.text", r.stdout)
}

func TestVersion(t *testing.T) {
	r := cciLint(t, t.TempDir(), "version")

	assert.Equal(t, 0, r.code, r.stderr)
	assert.True(t, strings.HasPrefix(r.stdout, "cci-lint has version "), r.stdout)
}

func TestRun_Native(t *testing.T) {
	r := cciLint(t, copyProject(t, "native"), "run")

	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "native.text", r.stdout)
}

func TestRun_Formats(t *testing.T) {
	dir := copyProject(t, "basic")

	args := []string{"run", "--show-stats"}
	files := []string{"tab", "html", "checkstyle", "code-climate", "junit-xml", "teamcity"}

	for _, name := range append(files, "sarif") {
		args = append(args, "--output."+name+".path=out/"+name)
	}

	r := cciLint(t, dir, args...)
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Empty(t, r.stdout)
	assert.Contains(t, r.stderr, " issues:\n* line-length: ")

	version := regexp.MustCompile(`Version [^<]+`)

	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(dir, "out", name))
		require.NoError(t, err)

		// The version of the page is that of the build.
		if name == "html" {
			data = version.ReplaceAll(data, []byte("Version X"))
		}

		golden(t, "basic."+name, normalize(string(data)))
	}

	data, err := os.ReadFile(filepath.Join(dir, "out", "sarif"))
	require.NoError(t, err)

	var sarif struct {
		Runs []struct{ Results []struct{ RuleID string } }
	}
	require.NoError(t, json.Unmarshal(data, &sarif))
	require.Len(t, sarif.Runs, 1)
	assert.NotEmpty(t, sarif.Runs[0].Results)
}

func TestRun_Preset(t *testing.T) {
	dir := copyProject(t, "idtech")

	// The parts of the preset that run tools are in TestExternal_Preset.
	config, err := os.ReadFile(filepath.Join(dir, ".cci-lint.yml"))
	require.NoError(t, err)

	config = append(config, "  disable: [clang-tidy, const-cast, const-method, identifier-naming]\nformatters:\n  disable: [clang-format]\n"...)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cci-lint.yml"), config, 0o600))

	r := cciLint(t, dir, "run", "src/Winding.h", "src/Winding.cpp")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = cciLint(t, dir, "run")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "idtech.text", r.stdout)

	// Not in the preset.
	r = cciLint(t, dir, "run", "--default=none", "-E", "void-params", "src/Render.h")
	assert.Contains(t, r.stdout, "src/Render.h:14:")
}

// googleTidyLinters are those of the preset that run clang-tidy.
var googleTidyLinters = []string{
	"address-of-operator", "braces", "c-style-cast", "clang-tidy",
	"explicit-constructor", "header-unnamed-namespace", "header-using", "identifier-naming",
	"integer-types", "long-double", "namespace-comments", "switch-default",
	"todo-owner", "use-nullptr", "use-override", "using-namespace",
	"virtual-default-arguments",
}

func TestRun_PresetGoogle(t *testing.T) {
	dir := copyProject(t, "google")

	// The parts of the preset that run tools are in TestExternal_PresetGoogle.
	config, err := os.ReadFile(filepath.Join(dir, ".cci-lint.yml"))
	require.NoError(t, err)

	config = append(config, "  disable: ["+strings.Join(googleTidyLinters, ", ")+"]\nformatters:\n  disable: [clang-format]\n"...)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".cci-lint.yml"), config, 0o600))

	r := cciLint(t, dir, "run", "src/url_table.h", "src/url_table.cc", "src/a_directory_with_a_long_name")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = cciLint(t, dir, "run")
	assert.Equal(t, 1, r.code, r.stderr)
	golden(t, "google.text", r.stdout)
}
