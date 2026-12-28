package processors

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
)

func writeSource(t *testing.T, name, src string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "with space é", name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	return path
}

func TestNolintSuppress(t *testing.T) {
	path := writeSource(t, "a.c", `int z;
int a; // nolint:Naming // why
int b; // nolint
int c; // nolint:nolintlint
int d; // NOLINT
// nolint:naming
int f(void)
{
}
`)

	var in []result.Issue

	for line := 0; line <= 9; line++ {
		for _, l := range []string{"naming", "misspell", linter.Typecheck, "nolintlint"} {
			in = append(in, issue(path, line, 1, l))
		}
	}

	out, err := NewNolint(NolintOptions{}).Process(in)
	require.NoError(t, err)

	got := map[string][]int{}
	for _, i := range out {
		got[i.FromLinter] = append(got[i.FromLinter], i.Line())
	}

	assert.Equal(t, map[string][]int{
		"naming":         {0, 1, 4, 5},
		"misspell":       {0, 1, 2, 4, 5, 6, 7, 8, 9},
		linter.Typecheck: {0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		"nolintlint":     {0, 1, 2, 3, 5, 6, 7, 8, 9},
	}, got)
}

func TestNolintUnreadableFile(t *testing.T) {
	var buf bytes.Buffer

	in := []result.Issue{issue(filepath.Join(t.TempDir(), "gone.c"), 1, 1, "x")}

	out, err := NewNolint(NolintOptions{Log: logutils.NewStderrLog(&buf, false)}).Process(in)
	require.NoError(t, err)
	assert.Equal(t, in, out)
	assert.Contains(t, buf.String(), "nolint directives are ignored")

	p := NewNolint(NolintOptions{})
	assert.Equal(t, "nolint", p.Name())

	out, err = p.Process(in)
	require.NoError(t, err)
	assert.Equal(t, in, out)
}

func TestNolintlint(t *testing.T) {
	const broken = "void g(void) {\n  a b c d ( ;\n}\n"

	at := func(line int, l string) result.Issue { return issue("", line, 0, l) }

	tests := []struct {
		name     string
		file     string // default a.c
		src      string
		notMain  bool
		noUnused bool
		noneRan  bool
		issues   []result.Issue // without a file name: in the file
		want     []string       // of nolintlint
	}{
		{name: "used", src: "int a; // nolint:naming\n", issues: []result.Issue{at(1, "naming")}},
		{name: "used in any case", src: "int a; // nolint:Naming\n", issues: []result.Issue{at(1, "naming")}},
		{name: "both used", src: "// nolint:naming\nint a; // nolint:naming\n", issues: []result.Issue{at(2, "naming")}},
		{name: "unused", src: "int z;\nint a; // nolint:naming // why\n", want: []string{"2:8 `// nolint:naming`: directive suppresses nothing"}},
		{name: "one of two unused", src: "int a; // nolint:naming,misspell\n", issues: []result.Issue{at(1, "naming")}, want: []string{"1:8 `// nolint:naming,misspell`: directive suppresses nothing of `misspell`"}},
		{name: "all unused", src: "int a; // nolint\n", want: []string{"1:8 `// nolint`: directive suppresses nothing of the enabled linters"}},
		{name: "all used", src: "int a; // nolint\n", issues: []result.Issue{at(1, "naming")}},
		{name: "not checked", src: "int a; // nolint:naming\n", noUnused: true},
		{name: "not enabled", src: "int a; // nolint:clang-format,naming\n", issues: []result.Issue{at(1, "naming")}},
		{name: "nothing ran", src: "int a; // nolint\nint b; // nolint:naming\n", noneRan: true},
		{name: "nolintlint is never unused", src: "int a; // nolint:nolintlint\n"},

		{name: "tool", src: "int a; // nolint:clang-tidy\n", want: []string{"1:8 `// nolint:clang-tidy`: directive suppresses nothing"}},
		{name: "tool in a header", file: "a.h", notMain: true, src: "int a; // nolint:clang-tidy\nint b; // nolint\nint c; // nolint:naming\n", want: []string{"3:8 `// nolint:naming`: directive suppresses nothing"}},
		{name: "tool in a conditional", src: "#if A\nint a; // nolint:clang-tidy\n#endif\n"},
		{name: "tool after a compile error", src: "int a; // nolint:clang-tidy\n", issues: []result.Issue{at(1, linter.Typecheck)}},
		{name: "tool after a compile error in a header", src: "int a; // nolint:clang-tidy\n", issues: []result.Issue{issue("/x/other.h", 1, 1, linter.Typecheck)}},
		{name: "code with a problem", src: broken + "int a; // nolint:naming\nint b; // nolint\n"},

		{name: "unknown", src: "int a; // nolint:foo\n", want: []string{"1:8 `// nolint:foo`: unknown linter `foo`"}},
		{name: "typo", src: "int a; // nolint:missspell\nint b; // nolint:Clang_Tidy\n", want: []string{
			"1:8 `// nolint:missspell`: unknown linter `missspell`, did you mean `misspell`?",
			"2:8 `// nolint:Clang_Tidy`: unknown linter `Clang_Tidy`, did you mean `clang-tidy`?",
		}},
		{name: "check of clang-tidy", src: "int a; // nolint:clang-analyzer-core.CallAndMessage\n", want: []string{
			"1:8 `// nolint:clang-analyzer-core.CallAndMessage`: `clang-analyzer-core.CallAndMessage` is a check of clang-tidy, " +
				"use `NOLINT(clang-analyzer-core.CallAndMessage)` or the name of the linter",
		}},
		{name: "typecheck", src: "int a; // nolint:typecheck\n", want: []string{"1:8 `// nolint:typecheck`: compiler errors can't be suppressed"}},
		{name: "no slashes", src: "int a; // nolint:naming why\n", issues: []result.Issue{at(1, "naming")}, want: []string{"1:8 `// nolint:naming`: write `//` before the reason"}},
		{name: "malformed", src: "int a; // nolint naming\nint b; // nolint(naming, foo)\nint c; // nolint important\n", want: []string{"1:8 `// nolint naming`: malformed directive, write `nolint:naming`"}},
		{name: "suppressed", src: "int a; // nolint:foo,nolintlint\n"},
		{name: "from the linter itself", src: "int a; // nolint\n", issues: []result.Issue{at(1, "nolintlint"), at(1, "naming")}, want: []string{"1:0 t"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.file == "" {
				tt.file = "a.c"
			}

			path := writeSource(t, tt.file, tt.src)

			for i := range tt.issues {
				if tt.issues[i].Pos.Filename == "" {
					tt.issues[i].Pos.Filename = path
				}
			}

			opts := NolintOptions{
				Files:      []string{path},
				Known:      []string{"clang-format", "clang-tidy", "misspell", "naming"},
				Ran:        []string{"misspell", "naming", "nolintlint"},
				RanOnMains: []string{"clang-tidy"},
				Mains:      []string{path},
				Settings:   &config.NolintlintSettings{Unused: !tt.noUnused},
			}

			if tt.notMain {
				opts.Mains = []string{path + ".c"}
			}

			if tt.noneRan {
				opts.Ran, opts.RanOnMains = nil, nil
			}

			out, err := Run(tt.issues, NewNolint(opts))
			require.NoError(t, err)

			var got []string

			for _, i := range out {
				if i.FromLinter == "nolintlint" {
					assert.Equal(t, path, i.FilePath())
					got = append(got, fmt.Sprintf("%d:%d %s", i.Line(), i.Column(), i.Text))
				}
			}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDistance(t *testing.T) {
	assert.Equal(t, 0, distance("", ""))
	assert.Equal(t, 3, distance("", "abc"))
	assert.Equal(t, 3, distance("kitten", "sitting"))
	assert.Equal(t, 1, distance("abc", "ac"))
}
