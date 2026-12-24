package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	p := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))

	return p
}

func TestLoad_Formats(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
	}{
		{
			name: "yaml", file: ".cci-lint.yml",
			content: "version: \"1\"\nrun:\n  timeout: 2m\n" +
				"linters:\n  default: none\n  enable: [line-length]\n" +
				"  settings:\n    line-length:\n      max: 80\n",
		},
		{
			name: "toml", file: ".cci-lint.toml",
			content: "version = \"1\"\n[run]\ntimeout = \"2m\"\n" +
				"[linters]\ndefault = \"none\"\nenable = [\"line-length\"]\n" +
				"[linters.settings.line-length]\nmax = 80\n",
		},
		{
			name: "json", file: ".cci-lint.json",
			content: `{"version":"1","run":{"timeout":"2m"},` +
				`"linters":{"default":"none","enable":["line-length"],` +
				`"settings":{"line-length":{"max":80}}}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			p := writeFile(t, dir, tt.file, tt.content)

			cfg, err := Load(LoadOptions{Dir: dir})
			require.NoError(t, err)

			assert.Equal(t, p, cfg.ConfigFile)
			assert.Equal(t, 2*time.Minute, cfg.Run.Timeout)
			assert.Equal(t, GroupNone, cfg.Linters.Default)
			assert.Equal(t, []string{"line-length"}, cfg.Linters.Enable)
			assert.Equal(t, 80, cfg.Linters.Settings.LineLength.Max)
			// Keys not in the file keep their defaults.
			assert.Equal(t, 1, cfg.Linters.Settings.LineLength.TabWidth)
		})
	}
}

func TestLoad_NoFileGivesDefaults(t *testing.T) {
	cfg, err := Load(LoadOptions{Dir: t.TempDir()})
	require.NoError(t, err)

	assert.Equal(t, NewDefault(), cfg)
}

func TestLoad_NoConfigIgnoresFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".cci-lint.yml", "not: valid")

	cfg, err := Load(LoadOptions{Dir: dir, NoConfig: true})
	require.NoError(t, err)
	assert.Empty(t, cfg.ConfigFile)
}

func TestLoad_ExplicitPath(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "custom/lint.yaml", "version: \"1\"\n")

	cfg, err := Load(LoadOptions{Path: p, Dir: t.TempDir()})
	require.NoError(t, err)
	assert.Equal(t, p, cfg.ConfigFile)
}

func TestLoad_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		wantErr string
	}{
		{name: "missing version", file: ".cci-lint.yml", content: "run: {}\n", wantErr: "missing property 'version'"},
		{name: "wrong version", file: ".cci-lint.yml", content: "version: \"2\"\n", wantErr: "/version"},
		{name: "unknown key", file: ".cci-lint.yml", content: "version: \"1\"\nfoo: 1\n", wantErr: "'foo' not allowed"},
		{name: "unknown linter", file: ".cci-lint.yml", content: "version: \"1\"\nlinters:\n  enable: [nope]\n", wantErr: "/linters/enable/0"},
		{name: "bad duration", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  timeout: soon\n", wantErr: "/run/timeout"},
		{name: "bad yaml", file: ".cci-lint.yml", content: "version: [\n", wantErr: "can't read config"},
		{name: "empty file", file: ".cci-lint.yml", content: "", wantErr: "missing property 'version'"},
		{name: "bad extension", file: "lint.ini", content: "", wantErr: "unsupported config extension"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			p := writeFile(t, dir, tt.file, tt.content)

			_, err := Load(LoadOptions{Path: p})
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestLoad_ZeroTimeout(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".cci-lint.yml", "version: \"1\"\nrun:\n  timeout: 0\n")

	cfg, err := Load(LoadOptions{Dir: dir})
	require.NoError(t, err)
	assert.Zero(t, cfg.Run.Timeout)
}

func TestFind_SearchesUpward(t *testing.T) {
	root := t.TempDir()
	p := writeFile(t, root, ".cci-lint.yaml", "version: \"1\"\n")
	deep := filepath.Join(root, "a", "b")
	require.NoError(t, os.MkdirAll(deep, 0o750))

	got, err := Find(deep)
	require.NoError(t, err)
	assert.Equal(t, p, got)
}

func TestFind_PrefersYmlOverOthers(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".cci-lint.json", "{}")
	p := writeFile(t, dir, ".cci-lint.yml", "version: \"1\"\n")

	got, err := Find(dir)
	require.NoError(t, err)
	assert.Equal(t, p, got)
}

func TestReferenceConfigIsValid(t *testing.T) {
	cfg := NewDefault()
	require.NoError(t, LoadFile(filepath.Join("..", "..", ".cci-lint.reference.yml"), cfg))
	assert.Equal(t, 4, cfg.Linters.Settings.LineLength.TabWidth)
}
