package processplugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccflags"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// playPlugin as the first argument makes the test binary a plugin that reports its working
// directory and the size of the request.
const playPlugin = "play-plugin"

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == playPlugin {
		data, _ := io.ReadAll(os.Stdin)
		dir, _ := os.Getwd()

		var req request
		if err := json.Unmarshal(data, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}

		fmt.Fprintln(os.Stderr, "played in "+filepath.Base(dir))
		fmt.Printf(`{"version": 1, "issues": [{"text": "%d files", "file": "a.c", "line": 1}]}`, len(req.Files))
		os.Exit(0)
	}

	os.Exit(m.Run())
}

// fixture is a project with a.c and a.h, both of 10 bytes.
type fixture struct {
	lc       *linter.Context
	log      *bytes.Buffer
	settings config.CustomLinter
	cmd      toolrun.Cmd // the last call
}

func newFixture(t *testing.T, out *toolrun.Output) *fixture {
	t.Helper()

	self, err := os.Executable()
	require.NoError(t, err)

	dir := t.TempDir()
	f := &fixture{log: &bytes.Buffer{}, settings: config.CustomLinter{Path: self}}

	var files []string

	for _, name := range []string{"a.c", "a.h"} {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte("int a = 1;"), 0o600))
		files = append(files, path)
	}

	pool := toolrun.NewPool(1)
	if out != nil {
		pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
			f.cmd = cmd
			return out, nil
		}
	}

	f.lc = &linter.Context{Files: files, BaseDir: dir, Pool: pool, Log: logutils.NewStderrLog(f.log, true)}

	return f
}

func (f *fixture) run(t *testing.T) ([]result.Issue, error) {
	t.Helper()

	return New("my-rule", &f.settings).Run(t.Context(), f.lc)
}

func (f *fixture) sent(t *testing.T) string {
	t.Helper()

	return strings.ReplaceAll(string(f.cmd.Stdin), jsonPath(t, f.lc.BaseDir), "BASE")
}

// jsonPath is path as it looks inside of a JSON string.
func jsonPath(t *testing.T, path string) string {
	t.Helper()

	data, err := json.Marshal(path)
	require.NoError(t, err)

	return strings.Trim(string(data), `"`)
}

func stdout(s string) *toolrun.Output { return &toolrun.Output{Stdout: []byte(s)} }

func TestRun_Process(t *testing.T) {
	f := newFixture(t, nil)
	f.settings.Args = []string{playPlugin}

	issues, err := f.run(t)
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{{
		FromLinter: "my-rule", Text: "2 files", Pos: result.Position{Filename: f.lc.Files[0], Line: 1},
	}}, issues)
	assert.Contains(t, f.log.String(), "played in "+filepath.Base(f.lc.BaseDir))
}

func TestRequest(t *testing.T) {
	f := newFixture(t, stdout(`{"version": 1}`))
	f.settings.Args = []string{"--strict"}

	issues, err := f.run(t)
	require.NoError(t, err)
	assert.Empty(t, issues)
	assert.Equal(t, []string{"--strict"}, f.cmd.Args)
	assert.Equal(t, f.lc.BaseDir, f.cmd.Dir)

	sep := jsonPath(t, string(filepath.Separator))
	files := `[{"path": "BASE` + sep + `a.c", "language": "c"}, {"path": "BASE` + sep + `a.h", "language": "c++"}]`

	// The zero Languages take ".h" for C.
	assert.JSONEq(t, `{"version": 1, "linter": "my-rule", "base_dir": "BASE", "fix": false, "settings": {}, "files": `+
		strings.Replace(files, "c++", "c", 1)+`}`, f.sent(t))

	f.settings.Settings = map[string]any{"allow": []any{"x"}, "max": 3}
	f.lc.Fix = true
	f.lc.Languages.Header = ccsyntax.CPP
	_, err = f.run(t)
	require.NoError(t, err)
	assert.JSONEq(t, `{"version": 1, "linter": "my-rule", "base_dir": "BASE", "fix": true,
		"settings": {"allow": ["x"], "max": 3}, "files": `+files+`}`, f.sent(t))
}

func TestRequest_CompilerFlags(t *testing.T) {
	f := newFixture(t, stdout(`{"version": 1}`))
	f.settings.CompilerFlags = true

	dir := f.lc.BaseDir
	entry := func(args string) compdb.Entry {
		return compdb.Entry{Directory: dir, File: "a.c", Arguments: strings.Fields(args)}
	}

	data, err := json.Marshal([]compdb.Entry{
		entry("cc -DX -Werror -c a.c -o a.o"), entry("cc -DX -c a.c -o a.pic.o"), entry("cc -DY -c a.c -o b.o"),
	})
	require.NoError(t, err)

	path := filepath.Join(dir, compdb.FileName)
	require.NoError(t, os.WriteFile(path, data, 0o600))

	db, err := compdb.Load(path)
	require.NoError(t, err)

	fallback, err := ccflags.NewFallback(config.Fallback{}, dir, ccsyntax.Languages{Base: dir})
	require.NoError(t, err)

	f.lc.Flags = ccflags.NewResolver(db, fallback)
	f.lc.Files = f.lc.Files[1:] // diff mode: only the header has changed
	f.lc.Mains = []string{filepath.Join(dir, "a.c")}

	_, err = f.run(t)
	require.NoError(t, err)

	var req request
	require.NoError(t, json.Unmarshal(f.cmd.Stdin, &req))
	assert.Equal(t, []file{{Path: filepath.Join(dir, "a.h"), Language: "c"}}, req.Files)
	assert.Equal(t, []mainFile{{
		file: file{Path: filepath.Join(dir, "a.c"), Language: "c"},
		CompileCommands: []compileCommand{
			{Directory: dir, Arguments: []string{"cc", "-DX", "a.c"}},
			{Directory: dir, Arguments: []string{"cc", "-DY", "a.c"}},
		},
	}}, req.MainFiles)
}

func TestIssues(t *testing.T) {
	out := &toolrun.Output{}
	f := newFixture(t, out)
	c, h := f.lc.Files[0], f.lc.Files[1]

	out.Stdout = []byte("\ufeff" + `{"version": 1, "future": {}, "issues": [
		{"text": " two\r\n  lines\n", "file": "./a.c", "line": 1, "column": 5, "severity": "info", "more": 1,
			"fix": {"edits": [{"start": 0, "end": 3, "new_text": "long"}, {"start": 10, "end": 10, "new_text": "\n"}]}},
		{"text": "absolute", "file": "` + jsonPath(t, h) + `", "line": 7},
		{"text": "absolute", "file": "a.h", "line": 7},
		{"text": "foreign", "file": "/usr/include/stdio.h", "line": 1,
			"fix": {"edits": [{"start": 0, "end": 99999999, "new_text": ""}]}}
	]}`)

	issues, err := f.run(t)
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{
		{
			FromLinter: "my-rule", Text: "two lines", Severity: "info",
			Pos: result.Position{Filename: c, Line: 1, Column: 5},
			Fix: &result.Fix{Edits: []result.Edit{
				{Filename: c, Start: 0, End: 3, NewText: "long"}, {Filename: c, Start: 10, End: 10, NewText: "\n"},
			}},
		},
		{FromLinter: "my-rule", Text: "absolute", Pos: result.Position{Filename: h, Line: 7}},
	}, issues)
	assert.Contains(t, f.log.String(), "dropped 2 issue(s)")
}

func TestInvalidResponse(t *testing.T) {
	issue := func(fields string) string {
		return `{"version": 1, "issues": [{"text": "ok", "file": "a.c", "line": 1}, {` + fields + `}]}`
	}
	fix := func(edits string) string {
		return issue(`"text": "t", "file": "a.c", "line": 1, "fix": {"edits": [` + edits + `]}`)
	}

	tests := map[string]struct{ out, want string }{
		"empty":           {" \n", "no response on stdout"},
		"not JSON":        {"checking a.c\n{}", `stdout starts with "checking a.c\n{}"`},
		"text after JSON": {`{"version": 1} done`, "after top-level value"},
		"no version":      {`{"issues": []}`, `no "version", want 1`},
		"other version":   {`{"version": 2, "issues": {}}`, "unknown version 2, want 1"},
		"wrong type":      {`{"version": 1, "issues": {}}`, "issues"},
		"no text":         {issue(`"text": " \n", "file": "a.c", "line": 1`), `issues[1]: "text" is missing`},
		"no file":         {issue(`"text": "t", "line": 1`), `"file" is missing`},
		"no line":         {issue(`"text": "t", "file": "a.c"`), `"line" is missing`},
		"line 0":          {issue(`"text": "t", "file": "a.c", "line": 0`), `"line" is 0`},
		"bad column":      {issue(`"text": "t", "file": "a.c", "line": 1, "column": -1`), `"column" is -1`},
		"no edits":        {fix(""), `"fix" has no "edits"`},
		"no new text":     {fix(`{"start": 1, "end": 2}`), "fix.edits[0]"},
		"backward":        {fix(`{"start": 2, "end": 1, "new_text": ""}`), "2 to 1 is not a range"},
		"negative":        {fix(`{"start": -1, "end": 1, "new_text": ""}`), "not a range"},
		"outside":         {fix(`{"start": 1, "end": 11, "new_text": ""}`), "ends at byte 11, but the file has 10"},
		"out of order": {
			fix(`{"start": 3, "end": 5, "new_text": ""}, {"start": 4, "end": 6, "new_text": ""}`),
			"fix.edits[1]: it starts before the end",
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, stdout(tt.out))

			issues, err := f.run(t)
			require.ErrorContains(t, err, tt.want)
			assert.Empty(t, issues)
		})
	}
}

func TestFailure(t *testing.T) {
	const found = `{"version": 1, "issues": [{"text": "t", "file": "a.c", "line": 1}]}`

	traceback := "Traceback\n" + strings.Repeat("  line\n", 20) + "KeyError: 'x'\n"

	issues, err := newFixture(t, &toolrun.Output{ExitCode: 1, Stderr: []byte(traceback)}).run(t)
	require.ErrorContains(t, err, "failed with exit code 1: ...")
	require.ErrorContains(t, err, "KeyError: 'x'")
	assert.Empty(t, issues)

	_, err = newFixture(t, &toolrun.Output{ExitCode: 1, Stdout: []byte("usage: x")}).run(t)
	require.ErrorContains(t, err, "failed with exit code 1")
	require.ErrorContains(t, err, "usage: x")

	// The issues that came before the failure are kept.
	issues, err = newFixture(t, &toolrun.Output{ExitCode: 3, Stdout: []byte(found)}).run(t)
	require.ErrorContains(t, err, "failed with exit code 3")
	assert.Len(t, issues, 1)

	issues, err = newFixture(t, stdout(strings.Replace(found, "{", `{"error": "no license", `, 1))).run(t)
	require.ErrorContains(t, err, "no license")
	assert.Len(t, issues, 1)
}

func TestProgram(t *testing.T) {
	dir := t.TempDir()
	name := "rule"

	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	path := filepath.Join(dir, "tools", name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, nil, 0o700))

	find := func(path string) (string, error) {
		return New("my-rule", &config.CustomLinter{Path: path}).program(dir)
	}

	got, err := find("tools/rule") // on Windows with PATHEXT
	require.NoError(t, err)
	assert.Equal(t, strings.ToLower(path), strings.ToLower(got))

	_, err = find("rule")
	require.ErrorContains(t, err, "linters.custom.my-rule.path")

	_, err = find("tools/other")
	require.ErrorContains(t, err, filepath.Join("tools", "other"))

	t.Setenv("PATH", filepath.Dir(path))

	got, err = find("rule")
	require.NoError(t, err)
	assert.Equal(t, strings.ToLower(path), strings.ToLower(got))

	if runtime.GOOS != "windows" {
		require.NoError(t, os.Chmod(path, 0o600))

		_, err = find("tools/rule")
		require.ErrorContains(t, err, "is it executable?")
	}
}

func TestScriptWithoutInterpreter(t *testing.T) {
	f := newFixture(t, nil)
	f.settings.Path = "./rule.bin"

	for _, text := range []string{"print()\n", "#!/no/such/interpreter\n"} {
		require.NoError(t, os.WriteFile(filepath.Join(f.lc.BaseDir, "rule.bin"), []byte(text), 0o700))

		_, err := f.run(t)
		require.ErrorContains(t, err, `a script needs a "#!" line`)
	}
}

func TestDesc(t *testing.T) {
	assert.Equal(t, "Runs the plugin x.", New("a", &config.CustomLinter{Path: "x"}).Desc())
	assert.Equal(t, "Checks.", New("a", &config.CustomLinter{Path: "x", Description: "Checks."}).Desc())
}
