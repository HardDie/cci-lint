package gotocleanup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

func TestTestdata(t *testing.T) {
	a := New(nil)
	assert.Equal(t, Name, a.Name)
	analysistest.Run(t, "testdata", a)
}

func lint(t *testing.T, s config.GotoCleanupSettings, src string) []result.Issue {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(&s)).Run(t.Context(), &linter.Context{
		Files:  []string{path},
		Syntax: ccsyntax.Options{SplitConditionals: true, GuessMacros: true},
	})
	require.NoError(t, err)

	return issues
}

func texts(issues []result.Issue) []string {
	var res []string

	for _, i := range issues {
		res = append(res, i.Text)
	}

	return res
}

func TestSettings(t *testing.T) {
	const (
		src = `int f(int a)
{
retry:
	if (a == 1)
		goto done;
	if (a == 2)
		goto retry;
	return 0;
done:
	if (a == 3)
		return 1;
	log_exit();
	free(a);
	return 2;
}
`
		label = "goto to label 'retry', which is not one of the allowed ones"
		back  = "goto jumps back to 'retry'"
		early = "return in the cleanup after 'done' skips the rest of it"
	)

	tests := []struct {
		name     string
		settings config.GotoCleanupSettings
		want     []string
	}{
		{"off", config.GotoCleanupSettings{}, nil},
		{"labels", config.GotoCleanupSettings{Labels: []string{"^out$", "on"}}, []string{label}},
		{"forward-only", config.GotoCleanupSettings{ForwardOnly: true}, []string{back}},
		{"early-exit", config.GotoCleanupSettings{EarlyExit: true}, []string{early}},
		{
			"all", config.GotoCleanupSettings{Labels: []string{"^done$"}, ForwardOnly: true, EarlyExit: true},
			[]string{label, back, early},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ElementsMatch(t, tt.want, texts(lint(t, tt.settings, src)))
			assert.ElementsMatch(t, tt.want, texts(lint(t, tt.settings, strings.ReplaceAll(src, "\n", "\r\n"))))
		})
	}
}

// With a list of labels any call is a part of the cleanup, but only after these labels.
func TestEarlyExitWithLabels(t *testing.T) {
	const src = `int f(int a)
{
	if (a)
		goto LABEL;
	return 0;
LABEL:
	if (a == 3)
		return 1;
	log_exit();
	return 2;
}
`

	s := config.GotoCleanupSettings{Labels: []string{"^out"}, EarlyExit: true}

	issues := lint(t, s, strings.ReplaceAll(src, "LABEL", "out"))
	require.Len(t, issues, 1)
	assert.Equal(t, 8, issues[0].Pos.Line)
	assert.Equal(t, 3, issues[0].Pos.Column)

	assert.Equal(t, []string{"goto to label 'next', which is not one of the allowed ones"},
		texts(lint(t, s, strings.ReplaceAll(src, "LABEL", "next"))))
	assert.Empty(t, lint(t, config.GotoCleanupSettings{EarlyExit: true}, strings.ReplaceAll(src, "LABEL", "out")))
}

// The parser sees one branch of an #if that cuts through a statement.
func TestSplits(t *testing.T) {
	const src = `int f(int a)
{
	if (a)
		goto out;
again:
#ifdef A
	if (a) {
#else
	if (b) {
#endif
		goto again;
	}
out:
#ifdef A
	if (a)
#endif
		return 1;
	free(a);
	return 2;
}
`

	assert.ElementsMatch(t, []string{
		"goto jumps back to 'again'",
		"return in the cleanup after 'out' skips the rest of it",
	}, texts(lint(t, config.GotoCleanupSettings{ForwardOnly: true, EarlyExit: true}, src)))
}

func TestInvalidLabel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte("int a;\n"), 0o600))

	l := ccanalysis.NewLinter(New(&config.GotoCleanupSettings{Labels: []string{"ok", "("}}))

	_, err := l.Run(t.Context(), &linter.Context{Files: []string{path, path}})
	require.ErrorContains(t, err, "labels: error parsing regexp")
	assert.Equal(t, 1, strings.Count(err.Error(), "labels: "))
}
