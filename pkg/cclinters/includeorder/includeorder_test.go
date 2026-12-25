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

	_, err = lint(t, &config.IncludeOrderSettings{
		Project: []string{"("}, Local: []string{"["},
		Overrides: []config.IncludeOrderOverride{{Path: ")"}, {Path: "a", Local: []string{"*"}}},
	}, src)
	require.ErrorContains(t, err, "project: ")
	require.ErrorContains(t, err, "local: ")
	require.ErrorContains(t, err, "overrides[0].path: ")
	require.ErrorContains(t, err, "overrides[1].local: ")
}

func TestDetect(t *testing.T) {
	settings := config.NewDefault().Linters.Settings.IncludeOrder
	settings.Detect = true

	analysistest.Run(t, "testdata/detect", New(&settings), "dhcp.c", "public.h")
}

func TestModuleDirs(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "src", "router") // "src" above the config does not count

	for _, name := range []string{
		"apps/dhcp/inc/dhcp.h", "apps/dhcp/src/pool.h", "apps/dhcp/inc/net/if.h", "apps/dns/inc/dns.h",
		"include/shared.h", "../inc/outside.h", "apps/ntp/headers/ntp.h",
	} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, nil, 0o600))
	}

	settings := config.NewDefault().Linters.Settings.IncludeOrder
	settings.Detect = true
	settings.Overrides = []config.IncludeOrderOverride{{Path: "^apps/ntp/", ModuleDirs: []string{"code", "headers"}}}
	a := New(&settings)

	bad := func(name, header string) bool {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte("#include "+header+"\n"), 0o600))

		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}, BaseDir: dir})
		require.NoError(t, err)

		return len(issues) > 0
	}

	for _, tt := range []struct {
		file, header string
		bad          bool
	}{
		{"apps/dhcp/src/a.c", `"dhcp.h"`, false},
		{"apps/dhcp/src/a.c", `"net/if.h"`, false},
		{"apps/dhcp/src/net/a.c", `"dhcp.h"`, false},
		{"apps/dhcp/src/net/a.c", `"pool.h"`, false},
		{"apps/dhcp/inc/net/a.h", `"dhcp.h"`, false},
		{"apps/dhcp/a.c", `"dhcp.h"`, false},
		{"apps/dhcp/src/a.c", `<dhcp.h>`, true},
		{"apps/dhcp/src/a.c", `<net/if.h>`, false},
		{"apps/dhcp/inc/a.h", `<dhcp.h>`, false},
		{"apps/dhcp/src/a.c", `"dns.h"`, true},
		{"apps/dhcp/src/a.c", `"shared.h"`, true},
		{"apps/b.c", `"dhcp.h"`, true},
		{"b.c", `"outside.h"`, true},
		{"b.c", `"shared.h"`, false},
		{"apps/ntp/code/a.c", `"ntp.h"`, false},
	} {
		assert.Equal(t, tt.bad, bad(tt.file, tt.header), "%s: %s", tt.file, tt.header)
	}
}

func TestLocal(t *testing.T) {
	const src = "#include \"dhcp/a.h\"\n#include <dhcp/b.h>\n\n#include <dns/a.h>\n#include \"dns/b.h\"\n#include \"gen.h\"\n"

	settings := config.NewDefault().Linters.Settings.IncludeOrder
	settings.Local = []string{"^dhcp/", `^gen\.h$`}
	settings.Project = []string{"^dhcp/", "^dns/"}
	settings.Detect = true // the patterns win

	texts, err := lint(t, &settings, src)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"local header <dhcp/b.h> should be included with quotes",
		`project header "dns/b.h" should be included with <>`,
		`local header "gen.h" should stand before the project headers`,
	}, texts)
}

func TestOverrides(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".cci-lint.yml")
	require.NoError(t, os.WriteFile(file, []byte(`version: "1"
linters:
  settings:
    include-order:
      project: [^dhcp/, ^dns/]
      detect: true
      overrides:
        - path: ^apps/dhcp/
          local: [^dhcp/]
        - path: ^linux/
          project: []
          order: [system, local]
          detect: false
          blank-lines: false
        - path: ^linux/new/
          blank-lines: true
`), 0o600))

	cfg := config.NewDefault()
	require.NoError(t, config.LoadFile(file, cfg))

	a := New(&cfg.Linters.Settings.IncludeOrder)

	run := func(name, src string) []string {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(src), 0o600))

		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}, BaseDir: dir})
		require.NoError(t, err)

		texts := make([]string, 0, len(issues))
		for _, issue := range issues {
			texts = append(texts, issue.Text)
		}

		return texts
	}

	const lease = "#include \"dhcp/lease.h\"\n"

	assert.Empty(t, run("apps/dhcp/a.c", lease))
	assert.Equal(t, []string{`project header "dhcp/lease.h" should be included with <>`}, run("apps/dns/a.c", lease))

	const kernel = "#include <linux/module.h>\n#include \"dhcp/lease.h\"\n"

	assert.Empty(t, run("linux/a.c", kernel))
	assert.Equal(t, []string{"local headers should have a blank line before them"}, run("linux/new/a.c", kernel))
}
