package printers

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

// Each format of the config writes its own kind of file, also without issues.
func TestPrinter_AllFormats(t *testing.T) {
	starts := map[string]string{
		"text": "a.c:3:1: too long", "tab": "a.c:3:1  line-length", "json": `{"Issues":[{`, "html": "<!DOCTYPE html>",
		"sarif": `{"version":"2.1.0"`, "checkstyle": "<?xml", "code-climate": "[{", "junit-xml": "<?xml",
		"teamcity": "##teamcity[inspectionType",
	}

	for _, issues := range [][]result.Issue{sample, nil} {
		var formats config.Formats

		wd := t.TempDir()
		for _, f := range formats.Paths() {
			*f.Path = f.Name
		}

		var out, errOut bytes.Buffer
		require.NoError(t, NewPrinter(formats, ToolInfo{Version: "v1"}, &out, &errOut, wd).Print(issues))
		assert.Empty(t, out.String()+errOut.String())
		assert.Len(t, formats.Paths(), len(starts))

		for _, f := range formats.Paths() {
			data, err := os.ReadFile(filepath.Join(wd, f.Name))
			require.NoError(t, err)

			if issues != nil {
				require.GreaterOrEqual(t, len(data), len(starts[f.Name]), f.Name)
				assert.Equal(t, starts[f.Name], string(data[:len(starts[f.Name])]), f.Name)
			}
		}
	}
}

func TestPrinter_JUnitExtended(t *testing.T) {
	for _, extended := range []bool{false, true} {
		formats := config.Formats{JUnitXML: config.JUnitXML{SimpleFormat: config.SimpleFormat{Path: "stdout"}, Extended: extended}}

		var out bytes.Buffer
		require.NoError(t, NewPrinter(formats, ToolInfo{}, &out, &out, t.TempDir()).Print(sample))
		assert.Equal(t, extended, bytes.Contains(out.Bytes(), []byte(`line="3"`)))
	}
}

func TestUTF16Columns(t *testing.T) {
	wd := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(wd, "a.c"), []byte("é = x;\r\n😀y\n"), 0o600))

	at := func(file string, line, column int) result.Issue {
		return result.Issue{Pos: result.Position{Filename: file, Line: line, Column: column}}
	}
	issues := []result.Issue{
		at("a.c", 1, 1), at("a.c", 1, 6), at("a.c", 2, 5), at("a.c", 2, 0), at("a.c", 2, 99), at("a.c", 9, 3), at("gone.c", 1, 4),
	}

	var got []int
	for _, i := range utf16Columns(issues, newLineReader(wd).line) {
		got = append(got, i.Pos.Column)
	}

	assert.Equal(t, []int{1, 5, 3, 0, 99, 3, 4}, got)
	assert.Equal(t, 6, issues[1].Pos.Column, "the issues of other formats stay as they are")
}

func TestLineReader(t *testing.T) {
	wd := t.TempDir()
	path := filepath.Join(wd, "a.c")
	require.NoError(t, os.WriteFile(path, []byte("one\r\ntwo"), 0o600))

	r := newLineReader(wd)

	for _, tt := range []struct {
		file string
		line int
		want string
		ok   bool
	}{{"a.c", 1, "one", true}, {path, 2, "two", true}, {"a.c", 3, "", false}, {"a.c", 0, "", false}, {"b.c", 1, "", false}, {"", 1, "", false}} {
		got, ok := r.line(tt.file, tt.line)
		assert.Equal(t, tt.want, got)
		assert.Equal(t, tt.ok, ok)
	}
}

func TestPrintStats(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintStats(&buf, nil))
	assert.Equal(t, "0 issues.\n", buf.String())

	buf.Reset()
	require.NoError(t, PrintStats(&buf, []result.Issue{{FromLinter: "b"}, {FromLinter: "c"}, {FromLinter: "a"}, {FromLinter: "c"}}))
	assert.Equal(t, "4 issues:\n* c: 2\n* a: 1\n* b: 1\n", buf.String())
}

func TestPrintTiming(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, PrintTiming(&buf, 1500*time.Millisecond, map[string]time.Duration{"slow": 3 * time.Second, "a": time.Second}))
	assert.Equal(t, "Run time: 1.5s\nWork of the linters, all files together: 4s\n* slow  3s  75.0%\n* a     1s  25.0%\n", buf.String())

	buf.Reset()
	require.NoError(t, PrintTiming(&buf, time.Second, nil))
	assert.Equal(t, "Run time: 1s\nWork of the linters, all files together: 0s\n", buf.String())
}
