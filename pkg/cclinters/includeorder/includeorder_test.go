package includeorder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestTestdata(t *testing.T) {
	settings := config.NewDefault().Linters.Settings.IncludeOrder
	settings.Project = []string{"^osix", "^ptp"} // ptp_debug.h is the own header of ptp_debug.c

	issues := analysistest.Run(t, "testdata", New(&settings), "ptp_debug.c")
	require.NotEmpty(t, issues)
	assert.Equal(t, 10, issues[0].Pos.Column)

	settings.Project = []string{"^osix", `^ptp(/|\.h$)`}
	analysistest.Run(t, "testdata", New(&settings))
}

func lint(t *testing.T, settings *config.IncludeOrderSettings, src string) ([]string, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

	issues, err := ccanalysis.NewLinter(New(settings)).Run(t.Context(), &linter.Context{Files: []string{path}})

	res := make([]string, 0, len(issues))
	for _, issue := range issues {
		res = append(res, issue.Text)
	}

	return res, err
}

func TestSettings(t *testing.T) {
	const src = "#include <stdio.h>\n#include \"b.h\"\n"

	texts, err := lint(t, nil, src)
	require.NoError(t, err)
	assert.Equal(t, []string{`local header "b.h" should stand before the system headers`}, texts)

	system := []string{config.IncludeSystem, config.IncludeLocal}

	texts, err = lint(t, &config.IncludeOrderSettings{Order: system, BlankLines: true}, src)
	require.NoError(t, err)
	assert.Equal(t, []string{"local headers should have a blank line before them"}, texts)

	texts, err = lint(t, &config.IncludeOrderSettings{Order: system}, src)
	require.NoError(t, err)
	assert.Empty(t, texts)

	// Groups that are not in the order.
	texts, err = lint(t, &config.IncludeOrderSettings{Order: system[:1], BlankLines: true}, src)
	require.NoError(t, err)
	assert.Empty(t, texts)

	texts, err = lint(t, nil, strings.ReplaceAll("#include \"b.h\"\n\n#include <stdio.h>\n", "\n", "\r\n"))
	require.NoError(t, err)
	assert.Empty(t, texts)

	_, err = lint(t, &config.IncludeOrderSettings{Project: []string{"("}}, src)
	require.ErrorContains(t, err, "project")
}
