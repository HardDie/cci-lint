package cppcheck

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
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
	"github.com/HardDie/cci-lint/pkg/tools"
)

// project is a directory with files, a fake cppcheck and its recorded calls.
type project struct {
	dir string
	lc  *linter.Context
	log bytes.Buffer

	mu    sync.Mutex
	calls [][]string
}

// newProject writes files; entries, if any, become the compilation database.
func newProject(t *testing.T, files map[string]string, entries ...compdb.Entry) *project {
	t.Helper()

	p := &project{dir: t.TempDir()}

	var paths []string

	for name, text := range files {
		path := filepath.Join(p.dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
		paths = append(paths, path)
	}

	slices.Sort(paths)

	var db *compdb.Database

	if len(entries) > 0 {
		for i := range entries {
			entries[i].Directory = p.dir
		}

		path := filepath.Join(t.TempDir(), compdb.FileName)
		require.NoError(t, compdb.Write(path, entries))

		var err error
		db, err = compdb.Load(path)
		require.NoError(t, err)
	}

	fallback, err := ccflags.NewFallback(config.Fallback{}, p.dir, ccsyntax.Languages{})
	require.NoError(t, err)

	p.lc = &linter.Context{
		Files:   paths,
		Flags:   ccflags.NewResolver(db, fallback),
		Tools:   map[string]tools.Program{"cppcheck": {Path: "/tools/cppcheck"}},
		Pool:    toolrun.NewPool(2),
		BaseDir: p.dir,
		Log:     logutils.NewStderrLog(&p.log, true),
	}

	return p
}

// answer sets the recorded output for every call.
func (p *project) answer(t *testing.T, output func(args []string) string) {
	t.Helper()

	p.lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		assert.Equal(t, "/tools/cppcheck", cmd.Path)

		p.mu.Lock()
		p.calls = append(p.calls, cmd.Args)
		p.mu.Unlock()

		data, err := os.ReadFile(filepath.Join("testdata", output(cmd.Args)))
		if err != nil {
			return nil, err
		}

		data = bytes.ReplaceAll(data, []byte("@DIR@"), []byte(filepath.ToSlash(p.dir)))

		return &toolrun.Output{Stderr: data}, nil
	}
}

func always(name string) func([]string) string { return func([]string) string { return name } }

func (p *project) issue(file string, line, column int, severity, text string) result.Issue {
	return result.Issue{
		FromLinter: "cppcheck", Text: text, Severity: severity,
		Pos: result.Position{Filename: filepath.Join(p.dir, filepath.FromSlash(file)), Line: line, Column: column},
	}
}

func cc(file string, flags ...string) compdb.Entry {
	return compdb.Entry{File: file, Arguments: append(append([]string{"cc"}, flags...), "-c", file)}
}

func isUnusedCall(args []string) bool { return slices.Contains(args, "--enable=unusedFunction") }

func TestRun_Findings(t *testing.T) {
	// Two calls of one file give the same findings.
	p := newProject(t, map[string]string{"a.c": "", "inc/s.h": ""}, cc("a.c", "-DA"), cc("a.c", "-DB"))
	p.answer(t, always("findings.xml"))

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)

	assert.ElementsMatch(t, []result.Issue{
		p.issue("a.c", 7, 13, "error", "Array 'a[2]' accessed at index 5, which is out of bounds. (arrayIndexOutOfBounds)"),
		p.issue("inc/s.h", 1, 41, "error", "Null pointer dereference: p (nullPointer)"),
		p.issue("a.c", 5, 11, "warning",
			"String literal compared with variable 'b'. Did you intend to use strcmp() instead? (literalWithCharPtrCompare)"),
		p.issue("a.c", 7, 12, "error", "Uninitialized variable: a (uninitvar)"),
	}, issues)

	require.Len(t, p.calls, 2)

	for _, args := range p.calls {
		assert.Equal(t, []string{"--xml", "--quiet", "--enable=warning,performance,portability"}, args[:3])
		assert.Contains(t, args, "--language=c")
		assert.Equal(t, filepath.Join(p.dir, "a.c"), args[len(args)-1])
	}

	assert.Contains(t, p.log.String(), "missingIncludeSystem")
	assert.NotContains(t, p.log.String(), "WARN")
}

func TestRun_Critical(t *testing.T) {
	for file, want := range map[string]string{
		"syntax.xml":    "Unmatched '('. (syntaxError)",
		"directive.xml": `#error caf\351 \001 (preprocessorErrorDirective)`,
	} {
		t.Run(file, func(t *testing.T) {
			p := newProject(t, map[string]string{"a.c": ""})
			p.answer(t, always(file))

			issues, err := New(nil).Run(t.Context(), p.lc)
			require.NoError(t, err)
			require.Len(t, issues, 1)
			assert.Equal(t, want, issues[0].Text)
			assert.Equal(t, "error", issues[0].Severity)
			assert.Equal(t, "cppcheck", issues[0].FromLinter)
			assert.NotContains(t, p.log.String(), "WARN")
		})
	}
}

func TestRun_CriticalOutsideOfFiles(t *testing.T) {
	p := newProject(t, map[string]string{"b.c": ""})
	p.answer(t, always("syntax.xml")) // about a.c

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues)
	assert.Contains(t, p.log.String(), "gave up on 1 of 1 files")
}

// cppcheck goes on without a header that has characters it can't read. A file counts once,
// whatever the number of its headers and compiler calls.
func TestRun_UnreadableHeaders(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "", "b.c": ""}, cc("a.c", "-DA"), cc("a.c", "-DB"), cc("b.c"))
	p.answer(t, always("unhandled.xml"))

	_, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)

	log := p.log.String()
	assert.Contains(t, log, "checked 2 of 2 files without some of their headers")
	assert.Contains(t, log, "one.h:1: The code contains")
	assert.Contains(t, log, "two.h:1: The code contains")
	assert.Equal(t, 2, strings.Count(log, "(2 files)"))
	assert.NotContains(t, log, "gave up")
}

// cppcheck can't read some attributes, so a syntax error gets a second try without them.
func TestRun_WithoutAttributes(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "", "inc/s.h": ""}, cc("a.c"))
	p.answer(t, func(args []string) string {
		if slices.Contains(args, "-D__attribute__(x)=") {
			return "findings.xml"
		}

		return "syntax.xml"
	})

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Len(t, p.calls, 2)
	assert.Len(t, issues, 4)
	assert.NotContains(t, p.log.String(), "gave up")
}

func TestRun_NoLocation(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": ""})
	p.lc.Pool.Exec = func(context.Context, toolrun.Cmd) (*toolrun.Output, error) {
		return &toolrun.Output{Stderr: []byte(`<?xml version="1.0"?><results version="2"><errors>` +
			`<error id="cppcheckError" severity="error" msg="lost"/>` +
			`<error id="someInfo" severity="information" msg="info"/>` +
			`<error id="valueFlow" severity="debug" msg="dbg"><location file="a.c" line="1"/></error>` +
			`</errors></results>`)}, nil
	}

	issues, err := New(nil).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues)

	for line := range strings.Lines(p.log.String()) {
		assert.Equal(t, strings.Contains(line, "lost (cppcheckError)"), strings.Contains(line, "WARN"), line)
	}

	assert.Equal(t, 3, strings.Count(p.log.String(), "\n"))
}

func TestRun_Unused(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "", "u.c": "", "inc/x.h": ""},
		cc("a.c", "-Iinc", "-DA=1", "-std=gnu17", "-include", "x.h"), cc("u.c"))

	var db *compdb.Database

	p.answer(t, func(args []string) string {
		if !isUnusedCall(args) {
			return "clean.xml"
		}

		var err error
		db, err = compdb.Load(strings.TrimPrefix(args[len(args)-1], "--project="))
		assert.NoError(t, err)

		return "unused.xml"
	})

	issues, err := New(&config.CppcheckSettings{Enable: []string{"style", "unusedFunction"}}).Run(t.Context(), p.lc)
	require.NoError(t, err)
	// The null pointer of the same output belongs to the call for a.c.
	assert.Equal(t, []result.Issue{p.issue("a.c", 2, 5, "warning", "The function 'never' is never used. (unusedFunction)")}, issues)

	require.Len(t, p.calls, 3)
	require.Len(t, db.Entries, 2)

	args := db.Entries[0].Arguments
	inc := filepath.ToSlash(filepath.Join(p.dir, "inc"))
	assert.Equal(t, []string{"cc", "-I" + inc, "-std=c17"}, args[:3])
	assert.Equal(t, []string{"-DA=1", "-include", inc + "/x.h", "-c", filepath.ToSlash(p.dir) + "/a.c"}, args[len(args)-5:])
}

func TestRun_UnusedSkipped(t *testing.T) {
	settings := &config.CppcheckSettings{Enable: []string{"unusedFunction"}}

	t.Run("broken file", func(t *testing.T) {
		p := newProject(t, map[string]string{"a.c": "", "u.c": ""})
		p.answer(t, func(args []string) string {
			if isUnusedCall(args) {
				return "unused_broken.xml"
			}

			return "clean.xml"
		})

		issues, err := New(settings).Run(t.Context(), p.lc)
		require.NoError(t, err)
		assert.Empty(t, issues)
		assert.Contains(t, p.log.String(), "unusedFunction is skipped")
		assert.Contains(t, p.log.String(), "a.c: Unmatched '('. (syntaxError)")
	})

	t.Run("only headers", func(t *testing.T) {
		p := newProject(t, map[string]string{"a.h": ""})
		p.answer(t, always("clean.xml"))

		_, err := New(settings).Run(t.Context(), p.lc)
		require.NoError(t, err)
		require.Len(t, p.calls, 1)
		assert.False(t, isUnusedCall(p.calls[0]))
		assert.Contains(t, p.log.String(), "there are only headers")
	})
}

// A guessed call lets cppcheck try the #if branches; a real one has the macros of its compiler.
func TestRun_Configurations(t *testing.T) {
	defines := func(p *project) []string {
		_, err := New(nil).Run(t.Context(), p.lc)
		require.NoError(t, err)
		require.Len(t, p.calls, 1)

		return slices.DeleteFunc(p.calls[0], func(a string) bool { return !strings.HasPrefix(a, "-D") })
	}

	p := newProject(t, map[string]string{"a.c": ""})
	p.answer(t, always("clean.xml"))
	assert.Empty(t, defines(p))

	p = newProject(t, map[string]string{"a.c": ""}, cc("a.c"))
	p.answer(t, always("clean.xml"))
	assert.Contains(t, defines(p), "-D__GNUC__=4")
}

func TestRun_Failures(t *testing.T) {
	tests := []struct {
		name string
		out  *toolrun.Output
		err  error
		want string
	}{
		{name: "exit code", out: &toolrun.Output{ExitCode: 1, Stdout: []byte("cppcheck: error: bad\n")}, want: "cppcheck failed with exit code 1: cppcheck: error: bad"},
		{name: "no xml", out: &toolrun.Output{Stderr: []byte("oops")}, want: "there is no XML"},
		{name: "cut xml", out: &toolrun.Output{Stderr: []byte("<?xml version=\"1.0\"?>\n<results><errors>")}, want: "can't parse the output"},
		{name: "not started", err: errors.New("no such file"), want: "no such file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newProject(t, map[string]string{"a.c": ""})
			p.lc.Pool.Exec = func(context.Context, toolrun.Cmd) (*toolrun.Output, error) { return tt.out, tt.err }

			_, err := New(&config.CppcheckSettings{Enable: []string{"unusedFunction"}}).Run(t.Context(), p.lc)
			require.ErrorContains(t, err, tt.want)
			require.ErrorContains(t, err, "a.c: ")
			require.ErrorContains(t, err, "unusedFunction: ")
		})
	}
}

func TestNew(t *testing.T) {
	l := New(&config.CppcheckSettings{
		Enable: []string{"style", "unusedFunction"}, Inconclusive: true, Suppress: []string{"uninit*", "x", "x"},
	})
	assert.Equal(t, []string{"--xml", "--quiet", "--enable=style", "--inconclusive", "--suppress=uninit*", "--suppress=x"},
		l.commonArgs(l.enable))
	assert.Equal(t, "cppcheck", l.Name())
	assert.NotEmpty(t, l.Desc())

	// An empty list means errors only.
	l = New(&config.CppcheckSettings{})
	assert.Equal(t, []string{"--xml", "--quiet"}, l.commonArgs(l.enable))
}

func TestIncludeArgs(t *testing.T) {
	args, file, err := includeArgs([]string{"/a b", "/c"}, nil)
	require.NoError(t, err)
	assert.Empty(t, file)
	assert.Equal(t, []string{"-I/a b", "-I/c"}, args)

	long := strings.Repeat("x", maxArgs)
	args, file, err = includeArgs([]string{"/a b", "/" + long}, nil)
	require.NoError(t, err)
	require.Len(t, args, 1)

	t.Cleanup(func() { _ = os.Remove(file) })
	assert.Equal(t, "--includes-file="+file, args[0])

	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "/a b\n/"+long+"\n", string(data))
}

func TestParse_BadEncoding(t *testing.T) {
	got, err := parse([]byte("warning: noise\n<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<results><errors>" +
		"<error id=\"x\" msg=\"caf\xe9\"/></errors></results>\n"))
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "caf? (x)", got[0].text())
}
