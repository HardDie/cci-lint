package includestyle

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
	a := New(nil)
	assert.Equal(t, "include-style", a.Name)

	issues := analysistest.Run(t, "testdata", a, "a.c")
	require.NotEmpty(t, issues)
	assert.Equal(t, 10, issues[0].Pos.Column)
	assert.Nil(t, issues[0].Fix)

	analysistest.Run(t, "testdata", a)
}

func TestHeaders(t *testing.T) {
	const src = `#include "unistd.h"
#include "sys/types.h"
#include "sys\stat.h"
#include "types.h"
#include "Unistd.h"
#include <unistd.h>
#include "stdio.h"
`

	path := filepath.Join(t.TempDir(), "a.c")
	require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(src, "\n", "\r\n")), 0o600))

	texts := func(headers ...string) []string {
		a := New(&config.IncludeStyleSettings{Headers: headers})

		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}})
		require.NoError(t, err)

		res := make([]string, 0, len(issues))
		for _, issue := range issues {
			res = append(res, issue.Text)
		}

		return res
	}

	standard := `standard header "stdio.h" should be included with <>`

	assert.Equal(t, []string{standard}, texts())
	assert.Equal(t, []string{
		`header "unistd.h" should be included with <>`,
		`header "sys/types.h" should be included with <>`,
		`header "sys\stat.h" should be included with <>`,
		standard,
	}, texts("unistd.h", `sys\types.h`, "sys/stat.h", "stdio.h"))
}
