package config

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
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
		{name: "unknown linter", file: ".cci-lint.yml", content: "version: \"1\"\nlinters:\n  enable: [nope]\n", wantErr: `linters.enable: unknown linter "nope"`},
		{name: "bad duration", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  timeout: soon\n", wantErr: "/run/timeout"},
		{name: "bad skip-dirs regex", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  skip-dirs: [\"(\"]\n", wantErr: "run.skip-dirs"},
		{
			name: "bad header path regex", file: ".cci-lint.yml",
			content: "version: \"1\"\nrun:\n  headers:\n    overrides:\n      - {path: \"(\", language: c}\n",
			wantErr: "run.headers.overrides",
		},
		{
			name: "bad fallback path regex", file: ".cci-lint.yml",
			content: "version: \"1\"\nrun:\n  fallback:\n    overrides:\n      - path: \"(\"\n",
			wantErr: "run.fallback.overrides",
		},
		{
			name: "fallback override without path", file: ".cci-lint.yml",
			content: "version: \"1\"\nrun:\n  fallback:\n    overrides:\n      - defines: [A]\n",
			wantErr: "missing property 'path'",
		},
		{name: "c++ standard for c", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  fallback:\n    c-std: c++17\n", wantErr: "/run/fallback/c-std"},
		{name: "c standard for c++", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  fallback:\n    cxx-std: c99\n", wantErr: "/run/fallback/cxx-std"},
		{name: "define with -D", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  fallback:\n    defines: [-DA]\n", wantErr: "/run/fallback/defines/0"},
		{name: "bad header language", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  headers:\n    language: go\n", wantErr: "/run/headers/language"},
		{
			name: "bad generated mode", file: ".cci-lint.yml",
			content: "version: \"1\"\nlinters:\n  exclusions:\n    generated: maybe\n", wantErr: "/linters/exclusions/generated",
		},
		{name: "empty compile-commands", file: ".cci-lint.yml", content: "version: \"1\"\nrun:\n  compile-commands: \"\"\n", wantErr: "/run/compile-commands"},
		{name: "unknown tool", file: ".cci-lint.yml", content: "version: \"1\"\ntools:\n  gcc: {}\n", wantErr: "'gcc' not allowed"},
		{name: "unknown tool key", file: ".cci-lint.yml", content: "version: \"1\"\ntools:\n  cppcheck: {foo: 1}\n", wantErr: "'foo' not allowed"},
		{name: "bad tool source", file: ".cci-lint.yml", content: "version: \"1\"\ntools:\n  cppcheck: {source: brew}\n", wantErr: "/tools/cppcheck/source"},
		{
			// YAML reads 23.10 as the number 23.1, so numbers are refused.
			name: "tool version without quotes", file: ".cci-lint.yml",
			content: "version: \"1\"\ntools:\n  clang-tidy: {version: 23.10}\n",
			wantErr: "at '/tools/clang-tidy/version': got number, want string",
		},
		{name: "tool version range", file: ".cci-lint.yml", content: "version: \"1\"\ntools:\n  clang-tidy: {version: \">=18\"}\n", wantErr: "/tools/clang-tidy/version"},
		{
			name: "tool source path without path", file: ".cci-lint.yml",
			content: "version: \"1\"\ntools:\n  cppcheck: {source: path}\n",
			wantErr: `tools.cppcheck: source "path" needs "path"`,
		},
		{
			name: "tool path with system", file: ".cci-lint.yml",
			content: "version: \"1\"\ntools:\n  cppcheck: {source: system, path: a}\n",
			wantErr: `tools.cppcheck: "path" needs source "path", got "system"`,
		},
		{
			name: "tool path without source", file: ".cci-lint.yml",
			content: "version: \"1\"\ntools:\n  cppcheck: {path: a}\n",
			wantErr: `tools.cppcheck: "path" needs source "path", got "managed"`,
		},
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
	assert.Equal(t, []HeaderOverride{{Path: "^src/engine/", Language: "c++"}}, cfg.Run.Headers.Overrides)
	assert.Equal(t, "build/compile_commands.json", cfg.Run.CompileCommands)
	assert.Equal(t, Fallback{
		FallbackFlags: FallbackFlags{
			CStd: "c99", CXXStd: "c++17",
			IncludeDirs: []string{"include"}, Defines: []string{"DEBUG=1"}, ExtraArgs: []string{"-pthread"},
		},
		Overrides: []FallbackOverride{
			{Path: "^tools/", FallbackFlags: FallbackFlags{CXXStd: "c++20", Defines: []string{"TOOLS"}}},
		},
	}, cfg.Run.Fallback)

	limit := 10 * time.Minute

	assert.Equal(t, Tools{
		AutoInstall: true, Timeout: 5 * time.Minute,
		ByName: map[string]Tool{
			"clang-tidy":            {Source: SourceManaged, Version: "23", Timeout: &limit},
			"clang-format":          {Source: SourceSystem, Version: "23.1"},
			"clang-include-cleaner": {Source: SourceManaged},
			"cppcheck":              {Source: SourcePath, Path: "tools/bin/cppcheck"},
		},
	}, cfg.Tools)
	assert.Equal(t, limit, cfg.Tools.TimeoutOf("clang-tidy"))
	assert.Equal(t, 5*time.Minute, cfg.Tools.TimeoutOf("cppcheck"))
}

func TestLoad_ToolDefaults(t *testing.T) {
	p := writeFile(t, t.TempDir(), ".cci-lint.yml", "version: \"1\"\ntools:\n  clang-tidy: {version: \"22\"}\n")

	cfg, err := Load(LoadOptions{Path: p})
	require.NoError(t, err)
	assert.True(t, cfg.Tools.AutoInstall)
	assert.Equal(t, Tool{Source: SourceManaged, Version: "22"}, cfg.Tools.Tool("clang-tidy"))
	assert.Equal(t, Tool{Source: SourceManaged}, cfg.Tools.Tool("cppcheck"))
}

func TestToolPath(t *testing.T) {
	root := t.TempDir()
	wd := filepath.Join(root, "src")

	cfg := NewDefault()
	assert.Empty(t, cfg.ToolPath("cppcheck", wd))

	cfg.Tools.ByName = map[string]Tool{"cppcheck": {Source: SourcePath, Path: "bin/cppcheck"}}
	assert.Equal(t, filepath.Join(wd, "bin", "cppcheck"), cfg.ToolPath("cppcheck", wd))

	cfg.ConfigFile = filepath.Join(root, ".cci-lint.yml")
	assert.Equal(t, filepath.Join(root, "bin", "cppcheck"), cfg.ToolPath("cppcheck", wd))
}

func TestCompileCommandsPath(t *testing.T) {
	root := t.TempDir()
	wd := filepath.Join(root, "src")

	cfg := NewDefault()
	assert.Empty(t, cfg.CompileCommandsPath(wd))

	cfg.Run.CompileCommands = "build/db.json"
	assert.Equal(t, filepath.Join(wd, "build", "db.json"), cfg.CompileCommandsPath(wd))

	cfg.ConfigFile = filepath.Join(root, ".cci-lint.yml")
	assert.Equal(t, filepath.Join(root, "build", "db.json"), cfg.CompileCommandsPath(wd))

	cfg.Run.CompileCommands = filepath.Join(wd, "db.json")
	assert.Equal(t, filepath.Join(wd, "db.json"), cfg.CompileCommandsPath(wd))
}

func TestDefaultSkipDirs(t *testing.T) {
	run := NewDefault().Run
	res, err := run.SkipDirPatterns()
	require.NoError(t, err)

	match := func(dir string) bool {
		return slices.ContainsFunc(res, func(re *regexp.Regexp) bool { return re.MatchString(dir) })
	}

	for _, dir := range []string{
		"third_party", "a/thirdparty", "3rdParty", "vendor", "zlib", "libs/zlib-1.3.1",
		"jpeg-6", "libs/jpeg6", "jpeg-6b", "libjpeg-turbo", "libpng", "libpng16",
		"WinQuake/dxsdk", "scitech", "VulkanSDK", "build/CMakeFiles",
	} {
		assert.True(t, match(dir), dir)
	}

	for _, dir := range []string{"src", "libs", "jpeg_decoder", "pngout", "sdk", "mod-sdk-setup", "vendors", "zlib_glue"} {
		assert.False(t, match(dir), dir)
	}

	run.SkipDirsUseDefault = false
	run.SkipDirs = []string{"^gen$"}
	res, err = run.SkipDirPatterns()
	require.NoError(t, err)
	assert.Len(t, res, 1)
}
