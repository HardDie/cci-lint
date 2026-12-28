package clangtidy

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/logutils"
	"github.com/HardDie/cci-lint/pkg/toolrun"
)

func TestWriteOptions(t *testing.T) {
	options := map[string]any{
		"b.Regexp": `^a\d+'(_r)?$`, "a.Flag": true, "a.Off": false, "a.Int": 1000000, "a.JSON": float64(1000000), "a.Float": 1.5,
	}

	const written = `
    'a.Flag': 'true'
    'a.Float': '1.5'
    'a.Int': '1000000'
    'a.JSON': '1000000'
    'a.Off': 'false'
    'b.Regexp': '^a\d+''(_r)?$'
`

	for name, tt := range map[string]struct {
		file    *string // nil means no config-file
		options map[string]any
		want    string
		err     string
	}{
		"no config-file": {options: options, want: "'InheritParentConfig': true\n'CheckOptions':" + written},
		"empty":          {file: new(""), options: options, want: "'CheckOptions':" + written},
		"comments only":  {file: new("# x\n"), options: options, want: "'CheckOptions':" + written},
		"other keys stay": {
			file:    new("---\r\n# c\r\nChecks: '-*,misc-*' # d\r\nInheritParentConfig: true\r\nExtraArgs: [-DA=yes, '1.50']\r\n...\r\n"),
			options: map[string]any{"a.B": "c"},
			want:    "Checks: '-*,misc-*'\nInheritParentConfig: true\nExtraArgs: [-DA=yes, '1.50']\n'CheckOptions':\n    'a.B': 'c'\n",
		},
		"mapping": {
			file:    new("CheckOptions:\n  x.Y: yes\n  a.B: old\nUser: me\n"),
			options: map[string]any{"a.B": "c", "a.C": 1},
			want:    "CheckOptions:\n    x.Y: yes\n    a.B: 'c'\n    'a.C': '1'\nUser: me\n",
		},
		"list": {
			file:    new("CheckOptions:\n  - {key: a.B, value: old}\n"),
			options: map[string]any{"a.B": "c"},
			want:    "CheckOptions:\n    - {key: a.B, value: old}\n    - 'key': 'a.B'\n      'value': 'c'\n",
		},
		"no value": {
			file: new("CheckOptions:\n"), options: map[string]any{"a.B": "c"}, want: "CheckOptions:\n    'a.B': 'c'\n",
		},
		"not a mapping":    {file: new("- a\n"), options: options, err: "not a mapping"},
		"bad CheckOptions": {file: new("CheckOptions: x\n"), options: options, err: "neither a mapping nor a list"},
		"not YAML":         {file: new("a: [\n"), options: options, err: "yaml: "},
	} {
		t.Run(name, func(t *testing.T) {
			configFile := ""
			if tt.file != nil {
				configFile = write(t, filepath.Join(t.TempDir(), "tidy.yml"), *tt.file)
			}

			path, remove, err := New(&config.ClangTidySettings{CheckOptions: tt.options}).writeOptions(configFile)
			if tt.err != "" {
				require.ErrorContains(t, err, "linters.settings.clang-tidy.config-file: "+configFile+": ")
				require.ErrorContains(t, err, tt.err)

				return
			}

			require.NoError(t, err)

			data, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(data))

			remove()
			assert.NoDirExists(t, filepath.Dir(path))
		})
	}
}

func TestRun_CheckOptions(t *testing.T) {
	dir := t.TempDir()
	files := []string{write(t, filepath.Join(dir, "a.c"), ""), write(t, filepath.Join(dir, "sub", "b.c"), "")}
	write(t, filepath.Join(dir, "sub", configName), "Checks: '*'\n")

	var (
		mu     sync.Mutex
		paths  []string
		checks []string
	)

	var log bytes.Buffer

	lc := newContext(t, dir, files)
	lc.Log = logutils.NewStderrLog(&log, false)
	lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		mu.Lock()
		defer mu.Unlock()

		path := option(cmd.Args, "--config-file")
		paths = append(paths, path)
		checks = append(checks, option(cmd.Args, "--checks"))

		if path != "" {
			assert.FileExists(t, path)
		}

		return &toolrun.Output{Stdout: []byte("warning: invalid configuration value 'x' for option 'a.B' [clang-tidy-config]\r\n")}, nil
	}

	_, err := New(&config.ClangTidySettings{CheckOptions: map[string]any{"a.B": 1}}).Run(t.Context(), lc)
	require.NoError(t, err)
	require.Len(t, paths, 2)
	assert.Equal(t, paths[0], paths[1])
	assert.NoFileExists(t, paths[0])
	assert.Contains(t, checks, "-clang-diagnostic-*", "Checks of the .clang-tidy are still seen")

	assert.Equal(t, 1, strings.Count(log.String(), "clang-tidy: invalid configuration value 'x' for option 'a.B'"))

	paths = nil

	log.Reset()

	_, err = New(&config.ClangTidySettings{CheckOptions: map[string]any{}}).Run(t.Context(), lc)
	require.NoError(t, err)
	assert.Equal(t, []string{"", ""}, paths)
	assert.Empty(t, log.String())
}

func TestRun_CheckOptionsBrokenConfigFile(t *testing.T) {
	dir := t.TempDir()
	file := write(t, filepath.Join(dir, "a.c"), "")
	path := write(t, filepath.Join(dir, "broken.yml"), "# c\nBogus: 1\n")

	lc := newContext(t, dir, []string{file})
	lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
		used := option(cmd.Args, "--config-file")
		assert.NotEqual(t, path, used)

		return &toolrun.Output{ExitCode: 1, Stderr: []byte(
			used + ":1:1: error: unknown key 'Bogus'\nBogus: 1\n^~~~~\nError: invalid configuration specified.\n")}, nil
	}

	_, err := New(&config.ClangTidySettings{
		ConfigFile: "broken.yml", CheckOptions: map[string]any{"a.B": 1},
	}).Run(t.Context(), lc)
	require.EqualError(t, err, file+": bad clang-tidy config: "+path+": error: unknown key 'Bogus'")
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return data
}
