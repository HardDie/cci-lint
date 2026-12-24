package ccflags

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/config"
)

// write creates files below root; names use "/".
func write(t *testing.T, root string, files map[string]string) {
	t.Helper()

	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	}
}

func newFallback(t *testing.T, cfg config.Fallback, base string) *Fallback {
	t.Helper()

	f, err := NewFallback(cfg, base, ccsyntax.Languages{
		Base:  base,
		Rules: []ccsyntax.HeaderRule{{Pattern: regexp.MustCompile(`^cpp/`), Lang: ccsyntax.CPP}},
	})
	require.NoError(t, err)

	return f
}

func TestFallback_Entry(t *testing.T) {
	base := t.TempDir()
	abs := filepath.Join(base, "abs")
	inc := func(dir string) string { return "-I" + filepath.Join(base, dir) }

	full := config.Fallback{
		FallbackFlags: config.FallbackFlags{
			CStd: "c99", CXXStd: "c++17",
			IncludeDirs: []string{"include", abs}, Defines: []string{"DEBUG=1"}, ExtraArgs: []string{"-Wall"},
		},
		Overrides: []config.FallbackOverride{
			{Path: `^tools/`, FallbackFlags: config.FallbackFlags{
				CStd: "c11", IncludeDirs: []string{"tools/inc"}, Defines: []string{"TOOLS"}, ExtraArgs: []string{"-UDEBUG"},
			}},
			{Path: `^tools/new/`, FallbackFlags: config.FallbackFlags{CStd: "c17", Defines: []string{"NEW"}}},
			{Path: `^other/`, FallbackFlags: config.FallbackFlags{Defines: []string{"OTHER"}}},
		},
	}

	tests := []struct {
		name string
		cfg  config.Fallback
		file string
		want []string // without the final -c and file
	}{
		{name: "no config, c", file: "a.c", want: []string{"clang", "-x", "c"}},
		{name: "no config, c++", file: "a.cc", want: []string{"clang++", "-x", "c++"}},
		{name: "no config, c header", file: "a.h", want: []string{"clang", "-x", "c-header"}},
		{name: "no config, c++ header by rule", file: "cpp/a.h", want: []string{"clang++", "-x", "c++-header"}},
		{name: "no config, inl", file: "a.inl", want: []string{"clang++", "-x", "c++-header"}},
		{
			name: "base, c", cfg: full, file: "a.c",
			want: []string{"clang", "-x", "c", "-std=c99", inc("include"), "-I" + abs, "-DDEBUG=1", "-Wall"},
		},
		{
			name: "base, c++ header", cfg: full, file: "a.hpp",
			want: []string{"clang++", "-x", "c++-header", "-std=c++17", inc("include"), "-I" + abs, "-DDEBUG=1", "-Wall"},
		},
		{
			name: "one override keeps the other standard", cfg: full, file: "tools/a.cpp",
			want: []string{
				"clang++", "-x", "c++", "-std=c++17", inc("include"), "-I" + abs, inc("tools/inc"),
				"-DDEBUG=1", "-DTOOLS", "-Wall", "-UDEBUG",
			},
		},
		{
			name: "two overrides in order", cfg: full, file: "tools/new/a.c",
			want: []string{
				"clang", "-x", "c", "-std=c17", inc("include"), "-I" + abs, inc("tools/inc"),
				"-DDEBUG=1", "-DTOOLS", "-DNEW", "-Wall", "-UDEBUG",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(base, filepath.FromSlash(tt.file))

			assert.Equal(t, compdb.Entry{
				Directory: base, File: file, Arguments: append(tt.want, "-c", file),
			}, newFallback(t, tt.cfg, base).Entry(file))
		})
	}
}

func TestNewFallback_BadRegex(t *testing.T) {
	_, err := NewFallback(config.Fallback{Overrides: []config.FallbackOverride{{Path: "("}}}, t.TempDir(), ccsyntax.Languages{})
	require.ErrorContains(t, err, "run.fallback.overrides")
}

// newProject returns a resolver for a project where src/a.cpp is built twice
// and includes inc/used.h, and nothing covers the other files.
func newProject(t *testing.T) (*Resolver, string) {
	t.Helper()

	root := t.TempDir()
	build := filepath.Join(root, "build")
	args := []string{"clang++", "-std=c++17", "-I../inc", "-MD", "-MF", "a.d", "-o", "a.o", "-c", "../src/a.cpp"}

	db, err := json.Marshal([]compdb.Entry{
		{Directory: build, File: "../src/a.cpp", Arguments: args, Output: "a.o"},
		{Directory: build, File: "../src/a.cpp", Arguments: append([]string{"clang++", "-DTWO"}, args[1:]...)},
	})
	require.NoError(t, err)

	write(t, root, map[string]string{
		"build/compile_commands.json": string(db),
		"src/a.cpp":                   "#include \"used.h\"\n#include \"part.c\"\n",
		"src/part.c":                  "int part;\n",
		"inc/used.h":                  "#pragma once\n#include \"dep.h\"\nnamespace n { constexpr int used = DEP; }\n",
		"inc/dep.h":                   "#pragma once\n#define DEP 1\n",
		"new.c":                       "#include \"dep.h\"\nint restrict_(int *restrict p) { return *p + DEP + FLAG; }\n",
		"new.cpp":                     "#include \"dep.h\"\nnamespace n { int v = DEP + FLAG; }\n",
		"new.h":                       "#pragma once\n#include \"dep.h\"\nint restrict_(int *restrict p);\n",
		"cpp/new.h":                   "#pragma once\n#include \"dep.h\"\nnamespace n { extern int v; }\n",
	})

	loaded, err := compdb.Load(filepath.Join(build, compdb.FileName))
	require.NoError(t, err)

	return NewResolver(loaded, newFallback(t, config.Fallback{FallbackFlags: config.FallbackFlags{
		CStd: "c99", CXXStd: "c++17", IncludeDirs: []string{"inc"}, Defines: []string{"FLAG=2"},
	}}, root)), root
}

func TestResolver_ForFile(t *testing.T) {
	r, root := newProject(t)

	own := r.ForFile(filepath.Join(root, "src", "a.cpp"))
	assert.Equal(t, FromDatabase, own.Origin)
	require.Len(t, own.Entries, 2)
	assert.Equal(t, "a.o", own.Entries[0].Output)

	used := filepath.Join(root, "inc", "used.h")
	assert.Equal(t, Calls{Origin: FromIncluder, Entries: []compdb.Entry{{
		Directory: filepath.Join(root, "build"), File: used,
		Arguments: []string{"clang++", "-std=c++17", "-I../inc", "-c", "-x", "c++-header", used},
	}}}, r.ForFile(used))

	// Only headers inherit.
	for _, name := range []string{"new.h", "new.c", "src/part.c"} {
		file := filepath.Join(root, filepath.FromSlash(name))
		assert.Equal(t, Calls{Origin: FromFallback, Entries: []compdb.Entry{r.fallback.Entry(file)}}, r.ForFile(file))
	}
}

func TestResolver_NoDatabase(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.h")
	got := NewResolver(nil, newFallback(t, config.Fallback{}, filepath.Dir(file))).ForFile(file)

	assert.Equal(t, FromFallback, got.Origin)
	require.Len(t, got.Entries, 1)
	assert.Equal(t, []string{"clang", "-x", "c-header", "-c", file}, got.Entries[0].Arguments)
}

// TestCompilersAccept runs the calls through the installed compilers.
func TestCompilersAccept(t *testing.T) {
	r, root := newProject(t)

	for _, compiler := range []string{"clang", "gcc"} {
		path, err := exec.LookPath(compiler)
		if err != nil {
			t.Logf("no %s", compiler)
			continue
		}

		var flags []string
		if compiler == "clang" {
			// Some gcc versions warn about "#pragma once" even in a "-header" language.
			flags = append(flags, "-Werror")
		}

		for _, name := range []string{"new.c", "new.cpp", "new.h", "cpp/new.h", "inc/used.h"} {
			t.Run(compiler+" "+name, func(t *testing.T) {
				e := r.ForFile(filepath.Join(root, filepath.FromSlash(name))).Entries[0]

				// Next to -fsyntax-only, clang warns that -c is unused.
				args := slices.Concat(e.Arguments[1:], flags)
				args[slices.Index(args, "-c")] = "-fsyntax-only"

				cmd := exec.CommandContext(t.Context(), path, args...)
				cmd.Dir = e.Directory
				out, err := cmd.CombinedOutput()
				require.NoError(t, err, "%s\n%s", cmd, out)
			})
		}
	}
}
