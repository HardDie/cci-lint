package commands

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/cache"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/exitcodes"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/lint/lintersdb"
	"github.com/HardDie/cci-lint/pkg/tools"
)

var testInfo = BuildInfo{GoVersion: "go1.x", Version: "v0.0.1", Commit: "abc", Date: "today"}

// envFakeTool has the output of the test binary when it plays an external tool.
const envFakeTool = "CCI_LINT_FAKE_TOOL_OUTPUT"

func TestMain(m *testing.M) {
	if out, ok := os.LookupEnv(envFakeTool); ok {
		fmt.Print(out)
		os.Exit(0)
	}

	// Not the cache of the user.
	dir, err := os.MkdirTemp("", "cci-lint-commands-")
	if err != nil {
		panic(err)
	}

	_ = os.Setenv(cache.EnvDir, dir)
	code := m.Run()
	_ = os.RemoveAll(dir)

	os.Exit(code)
}

// project creates files in a temp dir and makes it the working directory.
func project(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	writeFiles(t, dir, files)
	t.Chdir(dir)

	return dir
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	}
}

// nativeLinters leaves out the linters that run programs of this machine.
type nativeLinters struct{}

func (nativeLinters) Build(cfg *config.Config) ([]*linter.Config, error) {
	all, err := lintersdb.NewLinterBuilder().Build(cfg)
	return slices.DeleteFunc(all, func(lc *linter.Config) bool { return lc.Name() != "line-length" }), err
}

func run(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	o := &rootOptions{
		info: testInfo, stdout: &out, stderr: &errOut,
		linters: nativeLinters{}, loadManifest: tools.LoadManifest,
	}
	code := o.run(args)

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

func TestRun_OutputFlags(t *testing.T) {
	project(t, map[string]string{
		".cci-lint.yml": "version: \"1\"\noutput:\n  formats:\n    junit-xml: {path: stdout, extended: true}\n  show-stats: true\n",
		"a.c":           "/*" + strings.Repeat("a", 200) + "*/\n",
	})

	code, out, errOut := run("run")
	assert.Equal(t, exitcodes.IssuesFound, code, errOut)
	assert.Contains(t, out, `line="1"`)
	assert.Contains(t, errOut, "1 issues:\n* line-length: 1\n")
	assert.NotContains(t, errOut, "Run time")

	_, out, errOut = run("run", "--no-cache", "--output.junit-xml.path=", "--output.sarif.path=stdout", "--show-stats=false", "--show-timing")
	assert.True(t, strings.HasPrefix(out, `{"version":"2.1.0"`), out)
	assert.Contains(t, out, `"id":"line-length"`)
	assert.NotContains(t, errOut, "issues:")
	assert.Regexp(t, `Run time: .*\n.*\n(\* .*\n)*\* line-length +\S+ +\S+%\n`, errOut)
	assert.Contains(t, errOut, "* (parsing)")
}

func TestRun_FlagsWinOverConfig(t *testing.T) {
	dir := project(t, map[string]string{
		".cci-lint.yml": "version: \"1\"\nlinters: {default: none, enable: [line-length]}\n",
		"a.c":           longLine,
	})

	code, _, errOut := run("run", "-D", "line-length")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "no linters enabled")

	writeFiles(t, dir, map[string]string{
		".cci-lint.yml": "version: \"1\"\nlinters: {default: none, disable: [line-length]}\n",
	})

	code, _, errOut = run("run", "-E", "line-length")
	assert.Equal(t, exitcodes.Success, code, errOut)

	code, _, errOut = run("run", "-E", "line-length", "-D", "line-length")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "both enabled and disabled")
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

func TestDebugParse(t *testing.T) {
	dir := project(t, map[string]string{
		"src/a.c": "int a(void) { return 0; }\n",
		"src/b.h": "class B { int f() { return 1; } };\n",
	})

	code, out, errOut := run("debug", "parse", "--h-lang", "c++", "--live", "-o", "r.json", "src")
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.Contains(t, out, ".h parsed as c++; 0 files failed")
	assert.Contains(t, out, "parse time:")

	data, err := os.ReadFile(filepath.Join(dir, "r.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), `"path": "src/a.c"`)
	assert.Contains(t, string(data), `"language": "c++"`)

	code, _, errOut = run("debug", "parse", "-o", "r.csv", "src")
	require.Equal(t, exitcodes.Success, code, errOut)

	data, err = os.ReadFile(filepath.Join(dir, "r.csv"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "src/b.h,c,")
}

func TestDebugParseFilters(t *testing.T) {
	project(t, map[string]string{
		"src/a.c":        "void APIENTRY a(void) { }\n",
		"src/cpp/b.h":    "class B { int f() { return 1; } };\n",
		"src/vendor/v.c": "int v(void) { return 0; }\n",
	})

	code, out, errOut := run("debug", "parse",
		"--exclude", "/vendor/",
		"--h-lang-path", "/cpp/=c++",
		"--macro", "APIENTRY",
		"--top", "3",
		"-o", "r.csv", "src")
	require.Equal(t, exitcodes.Success, code, errOut)
	assert.Contains(t, out, ".h parsed as c (1 path rules); 0 files failed, 1 excluded")
	assert.Contains(t, out, "macros expanded in 1 files")
	assert.Contains(t, out, "all   files     2 ( 0.00% with problems)")
	assert.Contains(t, out, "top 3 by error bytes:")

	data, err := os.ReadFile("r.csv")
	require.NoError(t, err)
	assert.Contains(t, string(data), "src/cpp/b.h,c++,")
	assert.NotContains(t, string(data), "vendor")
}

func TestDebugParseBadFilters(t *testing.T) {
	project(t, map[string]string{"a.c": "int a;\n"})

	for _, args := range [][]string{
		{"--exclude", "("},
		{"--h-lang-path", "x"},
		{"--macro", "1X"},
	} {
		code, _, errOut := run(append([]string{"debug", "parse"}, args...)...)
		assert.Equal(t, exitcodes.Failure, code, args)
		assert.NotEmpty(t, errOut, args)
	}
}

func TestDebugParseBadFlags(t *testing.T) {
	project(t, map[string]string{"a.c": "int a;\n"})

	code, _, errOut := run("debug", "parse", "--h-lang", "go")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "unknown language")

	code, _, errOut = run("debug", "parse", "--format", "xml")
	assert.Equal(t, exitcodes.Failure, code)
	assert.Contains(t, errOut, "unknown format")
}

func TestDebugIsHidden(t *testing.T) {
	project(t, nil)

	_, out, _ := run("--help")
	assert.NotContains(t, out, "  debug ")
}
