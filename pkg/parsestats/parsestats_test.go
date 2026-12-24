package parsestats

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func write(t *testing.T, dir, name, content string) string {
	t.Helper()

	p := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))

	return p
}

const cppHeader = "class A {\npublic:\n\tint f() const { return 1; }\n};\n"

func TestAnalyzeFileClean(t *testing.T) {
	p := write(t, t.TempDir(), "a.c", "int a(void) { return 0; }\nint b(void) { return 1; }")

	f := AnalyzeFile(p, "a.c", Options{})
	assert.Empty(t, f.Err)
	assert.Equal(t, "a.c", f.Path)
	assert.Equal(t, "c", f.Language)
	assert.Equal(t, 2, f.Lines)
	assert.Equal(t, 2, f.Functions)
	assert.Zero(t, f.Problems())
	assert.GreaterOrEqual(t, f.ParseMS, 0.0)
	assert.Nil(t, f.Live)
}

func TestAnalyzeFileHeaderLang(t *testing.T) {
	p := write(t, t.TempDir(), "a.h", cppHeader)

	asC := AnalyzeFile(p, "a.h", Options{})
	assert.Equal(t, "c", asC.Language)
	assert.Positive(t, asC.Problems())

	asCPP := AnalyzeFile(p, "a.h", Options{HeaderLang: ccsyntax.CPP})
	assert.Equal(t, "c++", asCPP.Language)
	assert.Zero(t, asCPP.Problems())
	assert.Equal(t, 1, asCPP.Functions)
}

func TestAnalyzeFileLive(t *testing.T) {
	dir := t.TempDir()
	junk := write(t, dir, "junk.c", "int f(void) {\n#if 0\n\tbroken(\n#endif\n\treturn 0;\n}\n")
	plain := write(t, dir, "plain.c", "int f(void) { return 0; }\n")

	f := AnalyzeFile(junk, "junk.c", Options{Live: true})
	require.NotNil(t, f.Live)
	assert.True(t, f.LiveChanged)
	assert.Positive(t, f.Problems())
	assert.Zero(t, f.Live.Problems())
	assert.Equal(t, 1, f.FunctionsWithProblems)
	assert.Zero(t, f.Live.FunctionsWithProblems)

	g := AnalyzeFile(plain, "plain.c", Options{Live: true})
	require.NotNil(t, g.Live)
	assert.False(t, g.LiveChanged)
	assert.Equal(t, g.Counts, *g.Live)
}

func TestAnalyzeFileErrors(t *testing.T) {
	dir := t.TempDir()

	f := AnalyzeFile(write(t, dir, "a.txt", "x"), "a.txt", Options{})
	assert.NotEmpty(t, f.Err)

	f = AnalyzeFile(filepath.Join(dir, "missing.c"), "missing.c", Options{})
	assert.NotEmpty(t, f.Err)
}

func TestSummarize(t *testing.T) {
	files := []File{
		{Path: "a.c", Language: "c", Bytes: 100, Lines: 10, ParseMS: 1, Counts: Counts{Functions: 4}},
		{Path: "b.c", Language: "c", Bytes: 100, Lines: 10, ParseMS: 3, Counts: Counts{Errors: 2, Functions: 4, FunctionsWithProblems: 1, ErrorBytes: 20}},
		{Path: "c.cpp", Language: "c++", Bytes: 200, Lines: 20, ParseMS: 2, Counts: Counts{Missing: 1, Functions: 2, FunctionsWithProblems: 1}},
		{Path: "d.c", Err: "boom"},
	}

	s := Summarize(files, Options{})

	assert.Equal(t, "c", s.HeaderLang)
	assert.Equal(t, 1, s.FilesFailed)
	assert.Equal(t, 3, s.All.Files)
	assert.Equal(t, 2, s.All.FilesWithProblems)
	assert.InDelta(t, 66.67, s.All.FilesWithProblemsPct, 0.001)
	assert.Equal(t, 10, s.All.Functions)
	assert.Equal(t, 2, s.All.FunctionsWithProblems)
	assert.InDelta(t, 20.0, s.All.FunctionsWithProblemsPct, 0.001)
	assert.InDelta(t, 5.0, s.All.ErrorBytesPct, 0.001)
	assert.Equal(t, 2, s.ByLanguage["c"].Files)
	assert.Equal(t, 1, s.ByLanguage["c++"].Missing)
	assert.InDelta(t, 6.0, s.Timing.TotalMS, 0.001)
	assert.InDelta(t, 2.0, s.Timing.P50MS, 0.001)
	assert.InDelta(t, 3.0, s.Timing.P95MS, 0.001)
	assert.Equal(t, "b.c", s.Timing.MaxPath)
	assert.Nil(t, s.Live)
}

func TestPercentile(t *testing.T) {
	assert.Zero(t, percentile(nil, 50))

	v := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	assert.InDelta(t, 5.0, percentile(v, 50), 0)
	assert.InDelta(t, 10.0, percentile(v, 95), 0)
	assert.InDelta(t, 1.0, percentile(v, 0), 0)
}

func TestWriters(t *testing.T) {
	live := Counts{Errors: 1}
	files := []File{
		{Path: "a.c", Language: "c", Bytes: 1, Lines: 1, Counts: Counts{Errors: 2}, Live: &live, LiveChanged: true},
		{Path: "b.c", Err: "boom"},
	}
	s := Summarize(files, Options{Live: true})
	require.NotNil(t, s.Live)
	assert.Equal(t, 1, s.LiveFilesChanged)
	assert.Equal(t, 1, s.Live.Errors)

	var js bytes.Buffer
	require.NoError(t, WriteJSON(&js, Report{Summary: s, Files: files}))

	var back Report
	require.NoError(t, json.Unmarshal(js.Bytes(), &back))
	assert.Equal(t, files, back.Files)

	var cs bytes.Buffer
	require.NoError(t, WriteCSV(&cs, files))

	rows, err := csv.NewReader(&cs).ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 3)
	assert.Equal(t, csvHeader, rows[0])
	assert.Equal(t, "2", rows[1][5])
	assert.Equal(t, "1", rows[1][12])
	assert.Empty(t, rows[2][12])
	assert.Equal(t, "boom", rows[2][len(csvHeader)-1])

	var txt bytes.Buffer
	require.NoError(t, WriteText(&txt, s))
	assert.Contains(t, txt.String(), ".h parsed as c; 1 files failed")
	assert.Contains(t, txt.String(), "#if 0 blanked in 1 files")
}

func TestParseHeaderRule(t *testing.T) {
	r, err := ParseHeaderRule("^a=b/=c++")
	require.NoError(t, err)
	assert.Equal(t, ccsyntax.CPP, r.Lang)
	assert.True(t, r.Pattern.MatchString("a=b/x.h"))

	for _, bad := range []string{"no-lang", "(=c", "x=go"} {
		_, err := ParseHeaderRule(bad)
		assert.Error(t, err, bad)
	}
}

func TestAnalyzeFileHeaderRules(t *testing.T) {
	dir := t.TempDir()
	p := write(t, dir, "a.h", cppHeader)
	c := write(t, dir, "a.c", "int a;\n")

	rule, err := ParseHeaderRule("^cpp/=c++")
	require.NoError(t, err)

	opts := Options{HeaderRules: []HeaderRule{rule}}

	assert.Equal(t, "c++", AnalyzeFile(p, "cpp/a.h", opts).Language)
	assert.Equal(t, "c", AnalyzeFile(p, "other/a.h", opts).Language)
	assert.Equal(t, "c", AnalyzeFile(c, "cpp/a.c", opts).Language, "rules apply to .h only")

	opts.HeaderLang = ccsyntax.CPP
	assert.Equal(t, "c++", AnalyzeFile(p, "other/a.h", opts).Language)
}

func TestAnalyzeFileMacros(t *testing.T) {
	p := write(t, t.TempDir(), "a.c", "void APIENTRY f(void) { }\n")

	raw := AnalyzeFile(p, "a.c", Options{})
	assert.Positive(t, raw.Problems())
	assert.False(t, raw.MacrosChanged)

	m, err := ParseMacro("APIENTRY")
	require.NoError(t, err)

	f := AnalyzeFile(p, "a.c", Options{Macros: []Macro{m}, Live: true})
	assert.True(t, f.MacrosChanged)
	assert.Zero(t, f.Problems())
	assert.Equal(t, 1, f.Functions)
	require.NotNil(t, f.Live)
	assert.Zero(t, f.Live.Problems())

	s := Summarize([]File{raw, f}, Options{HeaderRules: []HeaderRule{{}}})
	assert.Equal(t, 1, s.MacroFilesChanged)
	assert.Equal(t, 1, s.HeaderRules)

	s.FilesExcluded = 3

	var txt bytes.Buffer
	require.NoError(t, WriteText(&txt, s))
	assert.Contains(t, txt.String(), ".h parsed as c (1 path rules); 0 files failed, 3 excluded")
	assert.Contains(t, txt.String(), "macros expanded in 1 files")
}

func TestWriteTop(t *testing.T) {
	files := []File{
		{Path: "clean.c", Counts: Counts{Functions: 3}},
		{Path: "bytes.c", Counts: Counts{Errors: 1, ErrorBytes: 500, Functions: 2}},
		{Path: "funcs.c", Counts: Counts{Errors: 9, ErrorBytes: 10, Functions: 9, FunctionsWithProblems: 7}},
		{Path: "failed.c", Err: "boom", Counts: Counts{Errors: 99, ErrorBytes: 999}},
	}

	var none bytes.Buffer
	require.NoError(t, WriteTop(&none, files, 0))
	assert.Empty(t, none.String())

	var b bytes.Buffer
	require.NoError(t, WriteTop(&b, files, 1))

	out := b.String()
	assert.Contains(t, out, "top 1 by error bytes:\n")
	assert.Contains(t, out, "top 1 by functions with problems:\n")
	assert.NotContains(t, out, "clean.c")
	assert.NotContains(t, out, "failed.c")

	byBytes, byFuncs, ok := strings.Cut(out, "top 1 by functions")
	require.True(t, ok)
	assert.Contains(t, byBytes, "bytes.c")
	assert.NotContains(t, byBytes, "funcs.c")
	assert.Contains(t, byFuncs, "funcs.c")
	assert.NotContains(t, byFuncs, "bytes.c")
}
