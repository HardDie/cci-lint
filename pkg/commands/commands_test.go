package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

var testInfo = BuildInfo{GoVersion: "go1.x", Version: "v0.0.1", Commit: "abc", Date: "today"}

// project creates files in a temp dir and makes it the working directory.
func project(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()

	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	}

	t.Chdir(dir)

	return dir
}

func run(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut, testInfo)

	return code, out.String(), errOut.String()
}

const longLine = "/* this comment line is longer than forty characters for sure */\n"

func TestRun_IssuesFound(t *testing.T) {
	project(t, map[string]string{
		".cci-lint.yml": "version: \"1\"\nlinters:\n  settings:\n    line-length:\n      max: 40\n",
		"src/a.c":       "int a;\n" + longLine,
	})

	code, out, errOut := run("run")
	assert.Equal(t, exitcodes.IssuesFound, code, errOut)
	assert.Equal(t, filepath.Join("src", "a.c")+":2:1: line is 64 characters long, max is 40 (line-length)\n", out)
}

func TestRun_Clean(t *testing.T) {
	project(t, map[string]string{"a.c": "int a;\n"})

	code, out, _ := run("run")
	assert.Equal(t, exitcodes.Success, code)
	assert.Empty(t, out)
}

func TestRun_Flags(t *testing.T) {
	project(t, map[string]string{"a.c": longLine})

	code, out, _ := run("run", "--no-config", "--issues-exit-code=7", "--output.json.path=stdout", "--timeout=1m", "-j", "1")
	assert.Equal(t, 0, code, "line is under the default 120")
	assert.JSONEq(t, `{"Issues":[]}`, out)

	code, _, errOut := run("run", "--default=none")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "no linters enabled")

	code, _, errOut = run("run", "-D", "line-length")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "no linters enabled")

	code, _, errOut = run("run", "-E", "nope")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, `unknown linter "nope"`)
}

func TestRun_IssuesExitCode(t *testing.T) {
	project(t, map[string]string{
		".cci-lint.yml": "version: \"1\"\nlinters:\n  settings:\n    line-length:\n      max: 10\n",
		"a.c":           longLine,
	})

	code, _, _ := run("run", "--issues-exit-code=0")
	assert.Equal(t, exitcodes.Success, code)

	code, _, _ = run("run", "--issues-exit-code=9")
	assert.Equal(t, 9, code)
}

func TestRun_NoSources(t *testing.T) {
	project(t, map[string]string{"README.md": "hi"})

	code, _, errOut := run("run")
	assert.Equal(t, exitcodes.NoSourceFiles, code)
	assert.Contains(t, errOut, "no C/C++ source files")
}

func TestRun_BadPath(t *testing.T) {
	project(t, nil)

	code, _, errOut := run("run", "missing")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "can't read missing")
}

func TestRun_InvalidConfig(t *testing.T) {
	project(t, map[string]string{".cci-lint.yml": "version: \"1\"\nbogus: true\n", "a.c": ""})

	code, _, errOut := run("run")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "'bogus' not allowed")
}

func TestLinters(t *testing.T) {
	project(t, nil)

	code, out, _ := run("linters")
	assert.Equal(t, exitcodes.Success, code)
	assert.Contains(t, out, "Enabled by your configuration linters:\nline-length: ")

	code, out, _ = run("linters", "--default=none")
	assert.Equal(t, exitcodes.Success, code)
	assert.Contains(t, out, "Disabled by your configuration linters:\nline-length: ")
}

func TestConfigPathAndVerify(t *testing.T) {
	dir := project(t, map[string]string{".cci-lint.yaml": "version: \"1\"\n"})

	code, out, _ := run("config", "path")
	assert.Equal(t, exitcodes.Success, code)

	want, err := filepath.EvalSymlinks(filepath.Join(dir, ".cci-lint.yaml"))
	require.NoError(t, err)

	got, err := filepath.EvalSymlinks(filepath.Clean(out[:len(out)-1]))
	require.NoError(t, err)
	assert.Equal(t, want, got)

	code, _, _ = run("config", "verify")
	assert.Equal(t, exitcodes.Success, code)

	code, _, _ = run("config", "path", "--no-config")
	assert.Equal(t, exitcodes.NoConfigFileDetected, code)
}

func TestConfigVerify_Errors(t *testing.T) {
	project(t, map[string]string{"bad.yml": "version: \"9\"\n"})

	code, _, errOut := run("config", "verify")
	assert.Equal(t, exitcodes.NoConfigFileDetected, code)
	assert.Contains(t, errOut, "no config file found")

	code, _, errOut = run("config", "verify", "-c", "bad.yml")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "/version")

	code, _, _ = run("config", "verify", "-c", "missing.yml")
	assert.Equal(t, exitcodes.Failure, code)
}

func TestVersion(t *testing.T) {
	code, out, _ := run("version")
	assert.Equal(t, exitcodes.Success, code)
	assert.Equal(t, "cci-lint has version v0.0.1 built with go1.x from abc on today\n", out)

	code, out, _ = run("version", "--json")
	assert.Equal(t, exitcodes.Success, code)
	assert.JSONEq(t, `{"GoVersion":"go1.x","Version":"v0.0.1","Commit":"abc","Date":"today"}`, out)
}

func TestUnknownCommand(t *testing.T) {
	code, _, errOut := run("nope")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "unknown command")
}
