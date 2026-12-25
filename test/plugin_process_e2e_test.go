//go:build e2e

package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// envFakePlugin makes the test binary a process plugin, see playPlugin.
const envFakePlugin = "CCI_LINT_FAKE_PLUGIN"

// playPlugin reports the calls of printf. The fix renames them to settings.replacement.
func playPlugin() error {
	var req struct {
		Version  int
		Fix      bool
		Settings struct{ Replacement string }
		Files    []struct{ Path, Language string }
		Mains    []struct {
			Path     string
			Commands []struct{ Arguments []string } `json:"compile_commands"`
		} `json:"main_files"`
	}

	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		return err
	}

	if req.Version != 1 || req.Settings.Replacement == "" {
		return errors.New("bad request")
	}

	type object = map[string]any

	issues := []object{}

	for _, f := range req.Files {
		src, err := os.ReadFile(f.Path)
		if err != nil {
			return err
		}

		for _, m := range regexp.MustCompile(`\bprintf\b`).FindAllIndex(src, -1) {
			issues = append(issues, object{
				"text": "printf in " + f.Language, "file": f.Path,
				"line": bytes.Count(src[:m[0]], []byte("\n")) + 1, "column": m[0] - bytes.LastIndexByte(src[:m[0]], '\n'),
				"fix": object{"edits": []object{{"start": m[0], "end": m[1], "new_text": req.Settings.Replacement}}},
			})
		}
	}

	for _, m := range req.Mains {
		for _, c := range m.Commands {
			issues = append(issues, object{"text": "built with " + c.Arguments[len(c.Arguments)-1], "file": m.Path, "line": 1})
		}
	}

	return json.NewEncoder(os.Stdout).Encode(object{"version": 1, "issues": issues})
}

// pluginProject has the plugins my-rule and flags-rule, none of them enabled.
func pluginProject(t *testing.T, linters string) string {
	t.Helper()

	self, err := os.Executable()
	require.NoError(t, err)

	dir := t.TempDir()
	program := "path: " + strconv.Quote(self) + ", settings: {replacement: log_info}"

	writeFile(t, filepath.Join(dir, ".cci-lint.yml"), "version: \"1\"\nlinters:\n  default: none\n  custom:\n"+
		"    my-rule: {type: process, description: Reports printf., "+program+"}\n"+
		"    flags-rule: {type: process, compiler-flags: true, "+program+"}\n"+linters)
	writeFile(t, filepath.Join(dir, "a.c"), "int f(void) {\n  printf(\"a\");\n  printf(\"b\"); // nolint:my-rule // wanted\n"+
		"  return 0; // nolint:my-rule // old\n}\n")
	writeFile(t, filepath.Join(dir, "b.cpp"), "void g() { printf(\"c\"); }\n")

	return dir
}

func TestProcessPlugin(t *testing.T) {
	env := append(os.Environ(), envFakePlugin+"=1")
	dir := pluginProject(t, "")

	run := func(code int, args ...string) result {
		t.Helper()

		r := runBinary(t, dir, env, args...)
		assert.Equal(t, code, r.code, r.stdout+r.stderr)

		return r
	}

	const inA = "a.c:2:3: printf in c (my-rule)\n"

	r := run(1, "run", "-E", "my-rule", "-E", "nolintlint")
	assert.Contains(t, r.stdout, inA)
	assert.Contains(t, r.stdout, "b.cpp:1:12: printf in c++ (my-rule)\n")
	assert.NotContains(t, r.stdout, "a.c:3:")
	assert.Regexp(t, `a\.c:4:\d+: .*nolint:my-rule.*\(nolintlint\)`, r.stdout)
	assert.NotContains(t, r.stdout, "unknown linter")

	assert.Contains(t, run(0, "linters").stdout, "my-rule: Reports printf.")

	r = run(1, "run", "-E", "flags-rule", "b.cpp")
	assert.Contains(t, r.stdout, "b.cpp:1: built with ")
	assert.Contains(t, r.stdout, "b.cpp (flags-rule)\n")

	run(0, "run", "-E", "my-rule", "--fix")

	got, err := os.ReadFile(filepath.Join(dir, "a.c"))
	require.NoError(t, err)
	assert.Contains(t, string(got), "  log_info(\"a\");\n  printf(\"b\"); // nolint")

	// Excluded by the name of the plugin.
	dir = pluginProject(t, "  enable: [my-rule]\n  exclusions:\n    rules: [{linters: [my-rule], path: ^b}]\n")
	assert.Equal(t, inA, run(1, "run").stdout)
}

func TestProcessPlugin_Failure(t *testing.T) {
	dir := pluginProject(t, "  enable: [my-rule]\n")

	// As a fake tool the program prints a text.
	r := runBinary(t, dir, append(os.Environ(), envFakeTool+"=hello"), "run")
	assert.Equal(t, 3, r.code, r.stdout)
	assert.Contains(t, r.stderr, "linter my-rule: ")
	assert.Contains(t, r.stderr, `stdout starts with "hello"`)

	writeFile(t, filepath.Join(dir, ".cci-lint.yml"), "version: \"1\"\nlinters:\n  default: none\n  enable: [my-rule]\n"+
		"  custom:\n    my-rule: {type: process, path: tools/missing}\n")

	r = cciLint(t, dir, "run")
	assert.Equal(t, 3, r.code, r.stdout)
	assert.Contains(t, r.stderr, "linters.custom.my-rule.path")
}
