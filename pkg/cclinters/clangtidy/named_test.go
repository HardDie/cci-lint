package clangtidy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	schemafiles "github.com/HardDie/cci-lint/jsonschema"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

// merged returns the linter that "run" makes of the clang-tidy linter, if raw is not nil, and the named ones.
func merged(t *testing.T, raw *config.ClangTidySettings, settings *config.LintersSettings, names ...string) *Linter {
	t.Helper()

	var lcs []*linter.Config
	if raw != nil {
		lcs = append(lcs, linter.NewConfig(New(raw)))
	}

	for _, c := range NamedChecks(settings) {
		if slices.Contains(names, c.Name) {
			lcs = append(lcs, linter.NewConfig(NewNamed(c)))
		}
	}

	lcs = Merge(lcs)
	require.Len(t, lcs, 1)

	return lcs[0].Linter.(*Linter)
}

func defaults() *config.LintersSettings { return &config.NewDefault().Linters.Settings }

func TestNamedChecks(t *testing.T) {
	var names, checks []string

	for _, c := range NamedChecks(defaults()) {
		names = append(names, c.Name)

		for _, check := range c.checks() {
			if c.texts[check] == nil {
				checks = append(checks, check)
			}
		}

		l := NewNamed(c)
		assert.Equal(t, c.Name, l.Name())
		assert.Equal(t, c.Doc, l.Desc())
	}

	assert.True(t, slices.IsSorted(names))
	slices.Sort(checks)
	assert.Equal(t, slices.Compact(slices.Clone(checks)), checks, "a check belongs to one linter, but for patterns")

	c := NamedCheck{Check: "google-build-namespaces"}
	assert.Equal(t, "https://clang.llvm.org/extra/clang-tidy/checks/google/build-namespaces.html", c.URL())
}

func TestNameKinds_Schema(t *testing.T) {
	type object map[string]json.RawMessage

	at := func(data []byte, path ...string) []byte {
		for _, key := range path {
			var o object
			require.NoError(t, json.Unmarshal(data, &o))
			require.Contains(t, o, key)
			data = o[key]
		}

		return data
	}

	var kinds []string
	require.NoError(t, json.Unmarshal(at(schemafiles.Schema, "properties", "linters", "properties", "settings",
		"properties", "identifier-naming", "propertyNames", "enum"), &kinds))
	assert.Equal(t, NameKinds, kinds)
}

func TestMerge(t *testing.T) {
	other := linter.NewConfig(nil)
	assert.Equal(t, []*linter.Config{other}, Merge([]*linter.Config{other}))

	l := merged(t, &config.ClangTidySettings{Checks: []string{"misc-*"}}, defaults(), "braces", "use-override")
	assert.Equal(t, "clang-tidy", l.Name())
	assert.True(t, l.raw)
	assert.Equal(t, []string{"misc-*"}, l.checks)
	assert.Len(t, l.named, 2)

	assert.Equal(t, "braces", merged(t, nil, defaults(), "braces").Name())
	assert.Equal(t, "clang-tidy", merged(t, nil, defaults(), "braces", "use-override").Name())
}

// capture runs l on one file and returns the --checks of its processes, and the config file if there is one.
func capture(t *testing.T, l *Linter, tidyFile, stdout string) (issues []result.Issue, checks, configs []string, log string) {
	t.Helper()

	dir := t.TempDir()
	file := write(t, filepath.Join(dir, "sub", "a.c"), "")

	if tidyFile != "" {
		write(t, filepath.Join(dir, configName), tidyFile)
	}

	var (
		mu  sync.Mutex
		buf bytes.Buffer
	)

	lc := newContext(t, dir, []string{file})
	lc.Log = logutils.NewStderrLog(&buf, false)
	lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		mu.Lock()
		defer mu.Unlock()

		checks = append(checks, option(cmd.Args, "--checks"))

		if path := option(cmd.Args, "--config-file"); path != "" {
			configs = append(configs, string(readFile(t, path)))
		}

		return &toolrun.Output{Stdout: []byte(stdout)}, nil
	}

	issues, err := l.Run(t.Context(), lc)
	require.NoError(t, err)

	return issues, checks, configs, buf.String()
}

func TestRun_NamedAlone(t *testing.T) {
	settings := defaults()
	settings.Braces.ShortStatementLines = 2

	issues, checks, configs, _ := capture(t, merged(t, nil, settings, "braces", "long-double"),
		"Checks: '*'\nCheckOptions: {readability-identifier-naming.FunctionCase: x}\n",
		"sub/a.c:1:1: warning: no braces (really) [google-readability-braces-around-statements,readability-braces-around-statements]\n"+
			"sub/a.c:2:1: warning: long double [google-runtime-float,-warnings-as-errors]\n"+
			"sub/a.c:3:1: error: broken [clang-diagnostic-error]\n")

	// Nothing of the .clang-tidy, and none of the default checks.
	assert.Equal(t, []string{
		"-*,-clang-diagnostic-*,google-readability-braces-around-statements,google-runtime-float",
	}, checks)
	require.Len(t, configs, 1)
	assert.NotContains(t, configs[0], "InheritParentConfig")
	assert.Contains(t, configs[0], "'google-readability-braces-around-statements.ShortStatementLines': '2'")

	var got []string
	for _, i := range issues {
		got = append(got, i.FromLinter+": "+i.Text)
	}

	assert.Equal(t, []string{"braces: no braces (really)", "long-double: long double", "typecheck: broken"}, got)
}

func TestRun_NamedWithTidy(t *testing.T) {
	raw := &config.ClangTidySettings{
		Checks:       []string{"misc-*", "-google-runtime-float"},
		CheckOptions: map[string]any{"misc-x.A": 1, "readability-identifier-naming.FunctionCase": "x"},
	}

	issues, checks, configs, log := capture(t, merged(t, raw, defaults(), "identifier-naming", "long-double"),
		"Checks: '*'\n", "sub/a.c:1:1: warning: x [misc-x]\nsub/a.c:2:1: warning: y [google-runtime-float]\n")

	assert.Equal(t, []string{
		"misc-*,-google-runtime-float,-clang-diagnostic-*,readability-identifier-naming,google-runtime-float",
	}, checks, "one process")
	require.Len(t, configs, 1)
	assert.Contains(t, configs[0], "InheritParentConfig")
	assert.Contains(t, configs[0], "misc-x.A")
	assert.NotContains(t, configs[0], "FunctionCase")

	require.Len(t, issues, 2)
	assert.Equal(t, "clang-tidy", issues[0].FromLinter)
	assert.Equal(t, "x (misc-x)", issues[0].Text)
	assert.Equal(t, "long-double", issues[1].FromLinter)

	assert.Contains(t, log, "-google-runtime-float has no effect, because the linter long-double is enabled")
	assert.Contains(t, log, "readability-identifier-naming.FunctionCase has no effect, because the linter identifier-naming")
}

// Options of names in a .clang-tidy can't be taken back, so those of cci-lint need a process without that file.
func TestRun_NamedSplit(t *testing.T) {
	const file = "Checks: '*'\nCheckOptions:\n  - {key: readability-identifier-naming.FunctionPrefix, value: x}\n"

	_, checks, configs, _ := capture(t, merged(t, &config.ClangTidySettings{}, defaults(), "identifier-naming", "braces"), file, "")
	assert.ElementsMatch(t, []string{
		"-clang-diagnostic-*,-readability-identifier-naming,google-readability-braces-around-statements",
		"-*,-clang-diagnostic-*,readability-identifier-naming",
	}, checks)
	require.Len(t, configs, 2)

	// All options of the others are set anyway.
	_, checks, _, _ = capture(t, merged(t, &config.ClangTidySettings{}, defaults(), "braces"), file, "")
	assert.Len(t, checks, 1)
}

func TestIdentifierNaming(t *testing.T) {
	c := identifierNaming(map[string]config.NameStyle{
		"enum-constant": {Case: "UPPER_CASE"}, "struct": {Suffix: "_t", Ignore: "^x$"}, "class": {Prefix: "id"},
	})
	assert.Equal(t, map[string]string{
		"EnumConstantCase": "UPPER_CASE", "StructSuffix": "_t", "StructIgnoredRegexp": "^x$", "ClassPrefix": "id",
	}, c.options)
	assert.True(t, strings.HasPrefix(c.URL(), "https://clang.llvm.org/extra/clang-tidy/checks/readability/"))
}

// One check finds several kinds of problems, and each goes to its linter.
func TestRun_NamedByText(t *testing.T) {
	const out = `sub/a.c:1:1: warning: Potential leak of memory pointed to by 'p' [clang-analyzer-unix.Malloc]
sub/a.c:2:1: warning: Use of memory after it is released [clang-analyzer-unix.Malloc]
sub/a.c:3:1: warning: Attempt to release already released memory [clang-analyzer-unix.Malloc]
sub/a.c:4:1: warning: new one [bugprone-new-one]
`

	run := func(raw *config.ClangTidySettings, names ...string) []string {
		issues, _, _, _ := capture(t, merged(t, raw, defaults(), names...), "", out)

		got := make([]string, len(issues))
		for i := range issues {
			got[i] = fmt.Sprintf("%d %s %t", issues[i].Pos.Line, issues[i].FromLinter, issues[i].NoRule)
		}

		return got
	}

	const stray = "4 clang-tidy true"

	assert.Equal(t, []string{"1 memory-leak false", "2 use-after-free false", "3 invalid-free false", stray},
		run(nil, "invalid-free", "memory-leak", "use-after-free"))
	assert.Equal(t, []string{"3 invalid-free false", stray}, run(nil, "invalid-free"), "the others are not enabled")
	assert.Equal(t, []string{"1 memory-leak false", stray}, run(nil, "memory-leak"))
	assert.Equal(t, []string{"1 memory-leak false", "2 clang-tidy false", "3 clang-tidy false", "4 clang-tidy false"},
		run(&config.ClangTidySettings{}, "memory-leak"))
}
