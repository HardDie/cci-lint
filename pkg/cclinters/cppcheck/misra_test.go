package cppcheck

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

func misraSettings() *config.CppcheckSettings {
	return &config.CppcheckSettings{Misra: config.CppcheckMisra{Enable: true}}
}

// fakePython puts a file with the name of Python in PATH; the pool of the test answers for it.
func fakePython(t *testing.T) string {
	t.Helper()

	name := "python3"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	dir := t.TempDir()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, nil, 0o700)) //nolint:gosec // it must look like a program
	t.Setenv("PATH", dir)

	return path
}

// answerMisra is a fake Python and a cppcheck that leaves a summary, by name of the source.
func (p *project) answerMisra(t *testing.T, version, xml string, summaries map[string]string) {
	t.Helper()

	python := fakePython(t)

	p.lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		if cmd.Path == python {
			return &toolrun.Output{Stdout: []byte(version + "\n")}, nil
		}

		p.mu.Lock()
		p.calls = append(p.calls, cmd.Args)
		p.mu.Unlock()

		file := cmd.Args[len(cmd.Args)-1]

		for _, a := range cmd.Args {
			if dir, ok := strings.CutPrefix(a, "--cppcheck-build-dir="); ok {
				summary := strings.ReplaceAll(summaries[filepath.Base(file)], "@DIR@", filepath.ToSlash(p.dir))
				if err := os.WriteFile(filepath.Join(dir, summaryName(file)), []byte(summary), 0o600); err != nil {
					return nil, err
				}
			}
		}

		return &toolrun.Output{Stderr: []byte(`<?xml version="1.0"?><results version="2"><errors>` +
			strings.ReplaceAll(xml, "@FILE@", filepath.ToSlash(file)) + `</errors></results>`)}, nil
	}
}

const (
	misraXML = `<error id="misra-c2012-10.4" severity="error" msg="misra violation (use --rule-texts)">` +
		`<location file="@FILE@" line="3" column="4"/></error>` +
		`<error id="misra-c2012-8.7" severity="error" msg="of one file"><location file="@FILE@" line="1" column="1"/></error>` +
		`<error id="misra-config" severity="error" msg="X is unknown"><location file="@FILE@" line="1" column="1"/></error>`
	summaryA = `{"summary":"MisraMacro","data":[{"name":"M","used":false,"file":"@DIR@/a.c","line":1,"column":0}]}` + "\n"
	summaryB = `{"summary":"MisraMacro","data":[{"name":"N","used":true,"file":"@DIR@/b.c","line":1,"column":0}]}` + "\n"
)

func TestMisra(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "", "b.c": "", "rules.txt": "Rule 10.4 Required\nOwn words\nabout it\n"})
	p.lc.Files = p.lc.Files[:2]
	p.answerMisra(t, "Python 3.9.6", misraXML, map[string]string{"a.c": summaryA, "b.c": summaryB})

	issues, err := New(misraSettings()).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.ElementsMatch(t, []result.Issue{
		p.issue("a.c", 3, 4, "warning", "MISRA rule 10.4 (misra-c2012-10.4)"),
		p.issue("b.c", 3, 4, "warning", "MISRA rule 10.4 (misra-c2012-10.4)"),
		p.issue("a.c", 1, 0, "warning", "MISRA rule 2.5 (misra-c2012-2.5)"),
	}, issues)
	assert.Contains(t, p.log.String(), "2 of 2 files may miss violations")

	var dirs []string

	for _, args := range p.calls {
		assert.Contains(t, args[0], `"script":"misra.py"`)
		assert.NoDirExists(t, strings.TrimPrefix(args[1], "--cppcheck-build-dir="))
		dirs = append(dirs, args[1])
	}

	assert.Len(t, slices.Compact(slices.Sorted(slices.Values(dirs))), 2, "each process has its own directory")

	settings := misraSettings()
	settings.Misra.RuleTexts = "rules.txt"
	settings.Suppress = []string{"misra-c2012-2.*"}
	issues, err = New(settings).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.ElementsMatch(t, []result.Issue{
		p.issue("a.c", 3, 4, "warning", "Own words about it (misra-c2012-10.4)"),
		p.issue("b.c", 3, 4, "warning", "Own words about it (misra-c2012-10.4)"),
	}, issues)
}

func TestMisra_Skipped(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "", "b.cpp": "", "c.cc": ""})
	p.answerMisra(t, "Python 3.12.0", "", map[string]string{"a.c": summaryA})

	issues, err := New(misraSettings()).Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues, "a C++ file may use the macro")
	assert.Equal(t, 1, strings.Count(p.log.String(), "2 C++ file(s) are not checked"))
	assert.Contains(t, p.log.String(), "2.3, 2.4, 2.5 and 8.7 are skipped")

	for _, args := range p.calls {
		assert.Equal(t, strings.HasSuffix(args[len(args)-1], "a.c"), strings.HasPrefix(args[0], "--addon="))
	}
}

func TestMisra_NoPythonForCXX(t *testing.T) {
	p := newProject(t, map[string]string{"b.cpp": ""})
	p.answer(t, always("clean.xml"))
	t.Setenv("PATH", t.TempDir())

	_, err := New(misraSettings()).Run(t.Context(), p.lc)
	require.NoError(t, err)
}

func TestMisra_Errors(t *testing.T) {
	run := func(t *testing.T, version, xml string, settings *config.CppcheckSettings) (*project, error) {
		t.Helper()

		p := newProject(t, map[string]string{"a.c": "", "empty.txt": "nothing\n"})
		p.lc.Files = p.lc.Files[:1]
		p.answerMisra(t, version, xml, nil)

		_, err := New(settings).Run(t.Context(), p.lc)

		return p, err
	}

	for _, version := range []string{"Python 2.7.18", "Python 3.6.1", "Microsoft Store"} {
		p, err := run(t, version, "", misraSettings())
		require.ErrorContains(t, err, "needs Python 3.7 or later in PATH")
		require.ErrorContains(t, err, "misra.enable to false")
		assert.Empty(t, p.calls, "it fails before the files")
	}

	for name, want := range map[string]string{"nope.txt": "rule-texts: open ", "empty.txt": "has no rules"} {
		settings := misraSettings()
		settings.Misra.RuleTexts = name
		p, err := run(t, "Python 3.9.6", "", settings)
		require.ErrorContains(t, err, want)
		assert.Empty(t, p.calls)
	}

	_, err := run(t, "Python 3.9.6", `<error id="internalError" severity="error" `+
		`msg="Bailing out from analysis: Checking file failed: Failed to execute addon 'misra' - exitcode is 1" verbose="Traceback"/>`, misraSettings())
	require.ErrorContains(t, err, "the MISRA addon failed: Traceback")
}

func TestSafeName(t *testing.T) {
	for _, name := range []string{"a.c", "sp ace-1_2.c", "größe.c", "a+b.c"} {
		assert.True(t, safeName.MatchString(name), name)
	}

	for _, name := range []string{"$(x).c", "`x`.c", "a;b.c", "a&b.c", `a"b.c`, "a'b.c", "a|b.c", "a\nb.c", `a\b.c`, "%PATH%.c", "a>b.c"} {
		assert.False(t, safeName.MatchString(name), name)
	}
}

func TestParseRuleTexts(t *testing.T) {
	got := parseRuleTexts([]byte("Rule 9.9 Required\nbefore\r\nAppendix A Summary of guidelines\r\nDir 1.1 Required\r\nNot a rule\r\n" +
		"Rule 1.1\r\nRequired\r\nFirst \xe9\r\nline\r\n\r\nrest\r\nPage 5\r\nmore\r\nRule 1.2 Advisory\r\nSecond\r\nAppendix B\r\nRule 1.3\r\nno\r\n"))
	assert.Equal(t, map[string]string{"1.1": "First é line rest", "1.2": "Second"}, got)
	assert.Empty(t, parseRuleTexts(nil))
}

func TestSummaryName(t *testing.T) {
	for file, want := range map[string]string{
		"/x/a.c": "a.a1.ctu-info", "/x.y/b": "b.a1.ctu-info", "/x/a.b.c": "a.b.a1.ctu-info",
	} {
		assert.Equal(t, want, summaryName(file))
	}
}

func TestProjectNames(t *testing.T) {
	n := func(id, file string, line int) *name { return &name{Name: id, File: file, Line: line} }
	decl := func(id, file string, line int) *name { return &name{Name: id, File: file, Line: line, Decl: true} }
	used := func(id, file string, line int) *name { return &name{Name: id, File: file, Line: line, Used: true} }

	p := newProjectNames()
	p.addNames("MisraTypedefInfo", []*name{n("h_t", "h.h", 1), n("x_t", "a.c", 1), used("d_t", "a.c", 2)})
	p.addNames("MisraTypedefInfo", []*name{used("h_t", "h.h", 1), used("d_t", "b.c", 2)})
	p.addNames("MisraTagName", []*name{used("s", "a.c", 3), used("s", "b.c", 3), n("t", "a.c", 4)})
	p.addNames("MisraMacro", []*name{n("USED", "h.h", 2), n("FREE", "h.h", 3)})
	p.addNames("MisraMacro", []*name{used("USED", "h.h", 2), n("FREE", "h.h", 3)})
	p.addNames("MisraExternalIdentifiers", []*name{
		decl("f", "h.h", 4), decl("f", "h.h", 4), decl("g", "h.h", 5), decl("g", "a.c", 5),
		n("main", "a.c", 6), n("main", "b.c", 6), n("twice", "a.c", 7), n("twice", "b.c", 7), n("only", "a.c", 8), n("both", "a.c", 9),
	})
	p.addNames("MisraInternalIdentifiers", []*name{
		n("inl", "h.h", 6), n("inl", "h.h", 6), n("st", "a.c", 10), n("st", "b.c", 10),
	})
	p.addNames("MisraLocalIdentifiers", []*name{n("only", "b.c", 11)})
	p.addNames("MisraUsage", []*name{n("only", "a.c", 0), n("only", "a.c", 0), n("both", "a.c", 0), n("both", "b.c", 0)})

	var got []string
	for _, r := range p.finish() {
		got = append(got, r.rule+" "+r.name.File+" "+r.name.Name)
	}

	assert.Equal(t, []string{
		"2.3 a.c x_t", "5.6 a.c d_t", "5.7 a.c s", "2.4 a.c t", "8.5 a.c g", "8.6 a.c twice", "5.8 a.c only", "8.7 a.c only", "5.9 a.c st",
		"5.6 b.c d_t", "5.7 b.c s", "8.6 b.c twice", "5.9 b.c st", "5.8 b.c only", "2.5 h.h FREE", "8.5 h.h g",
	}, got)

	require.Error(t, p.add([]byte("{")))
	require.Error(t, p.add([]byte(`{"summary":"MisraUsage","data":1}`)))
	require.NoError(t, p.add([]byte("\n{\"summary\":\"Other\",\"data\":1}\n")))
}

func TestMisraFilter(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": "struct s { int a, b; };\nint f(int al)\n{\n    int x = 1, y;\n    y = (x, al);\n    return y + 1l;\n}\nunion u { int a; } v;\n"})
	file := filepath.Join(p.dir, "a.c")

	var m misraFilter

	for want, places := range map[bool][]place{
		true: {
			{"17.3", name{Line: 1}}, {"7.3", name{Line: 5, Column: 13}},
			{"12.3", name{Line: 1, Column: 17}}, {"12.3", name{Line: 4, Column: 14}},
			{"19.2", name{Line: 8, Column: 20}},
		},
		false: {
			{"7.3", name{Line: 6, Column: 16}}, {"7.3", name{Line: 60, Column: 1}}, {"12.3", name{Line: 5, Column: 11}}, {"10.4", name{Line: 1}},
			{"19.2", name{Line: 8, Column: 1}},
		},
	} {
		for _, at := range places {
			pos := result.Position{Filename: file, Line: at.name.Line, Column: at.name.Column}
			assert.Equal(t, want, m.wrong(p.lc, at.rule, pos), "%s %v", at.rule, pos)
		}
	}

	assert.False(t, m.wrong(p.lc, "12.3", result.Position{Filename: "nope.c", Line: 1, Column: 1}))
}
