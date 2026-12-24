package cppcheck

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccsyntax"
	"github.com/HardDie/cci-lint/pkg/compdb"
)

var linux = target{os: "linux", arch: "amd64"}

func TestNewCall(t *testing.T) {
	dir := t.TempDir()
	in := func(name string) string { return filepath.Join(dir, name) }

	require.NoError(t, os.Mkdir(in("inc"), 0o750))
	require.NoError(t, os.WriteFile(in("inc/forced.h"), nil, 0o600))
	require.NoError(t, os.WriteFile(in("local.h"), nil, 0o600))

	abs := in("abs dir")

	tests := []struct {
		name string
		file string // "" is a.c
		args []string
		want call
	}{
		{
			name: "gnu joined",
			args: []string{"gcc", "-Iinc", "-isystemsys", "-iquoteq", "-idirafterlast", "-DA", `-DS="a b"`, "-UB", "-std=gnu11", "a.c"},
			want: call{language: "c", std: "c11", includeDirs: []string{in("q"), in("inc"), in("sys"), in("last")},
				defines: []string{"A", `S="a b"`}, undefines: []string{"B"}},
		},
		{
			name: "gnu separate",
			args: []string{"gcc", "-I", abs, "-isystem", "sys", "-D", "F(x)=x", "-U", "B", "-include", "forced.h", "-imacros", "local.h", "-I", "inc", "--", "a.c"},
			want: call{language: "c", includeDirs: []string{abs, in("inc"), in("sys")}, defines: []string{"F(x)=x"}, undefines: []string{"B"},
				forced: []string{in("inc/forced.h"), in("local.h")}},
		},
		{
			name: "missing forced include",
			args: []string{"gcc", "-include", "nope.h", "a.c"},
			want: call{language: "c", forced: []string{in("nope.h")}},
		},
		{
			name: "Xclang pair",
			args: []string{"clang", "-Xclang", "-include", "-Xclang", "local.h", "a.c"},
			want: call{language: "c", forced: []string{in("local.h")}},
		},
		{name: "x joined", args: []string{"gcc", "-xc++", "a.c"}, want: call{language: "c++"}},
		{name: "x header", args: []string{"gcc", "-x", "c-header", "a.h"}, file: "a.h", want: call{language: "c"}},
		{name: "x none", args: []string{"gcc", "-x", "none", "a.cpp"}, file: "a.cpp", want: call{language: "c++"}},
		{name: "g++ takes c for c++", args: []string{"ccache", "/usr/bin/g++", "a.c"}, want: call{language: "c++"}},
		{
			name: "cl",
			args: []string{"cl.exe", "/Iinc", "/I", abs, "/external:I", "sys", "/imsvc", "sys2", "/D", "A=1", "/DB", "/UC", "/FIlocal.h", "/std:c++20", "/TP", "a.c"},
			want: call{language: "c++", std: "c++20", includeDirs: []string{in("inc"), abs, in("sys"), in("sys2")},
				defines: []string{"A=1", "B"}, undefines: []string{"C"}, forced: []string{in("local.h")}},
		},
		{
			name: "clang-cl with dashes and unknown standard",
			args: []string{"clang-cl", "-DA", "-FI", "local.h", "-std:c++latest", "/Tca.c"},
			want: call{language: "c", defines: []string{"A"}, forced: []string{in("local.h")}},
		},
		{
			name: "a file in /Users is not -U", // as clang-cl reads it
			args: []string{"clang-cl", "/Users/x/a.c"},
			want: call{language: "c"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.file == "" {
				tt.file = "a.c"
			}

			tt.want.file = in(tt.file)
			e := compdb.Entry{Directory: dir, File: tt.file, Arguments: tt.args}
			got := newCall(e, in(tt.file), ccsyntax.Languages{}, linux)
			got.predefined, got.platform = nil, ""
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestNewCall_Predefined(t *testing.T) {
	e := compdb.Entry{Directory: "/d", File: "a.c", Arguments: []string{"gcc", "-D__GNUC__=13", "-U__linux__", "a.c"}}
	c := newCall(e, "/d/a.c", ccsyntax.Languages{}, linux)
	assert.NotContains(t, c.predefined, "__GNUC__=4")
	assert.NotContains(t, c.predefined, "__linux__=1")
	assert.Contains(t, c.predefined, "__x86_64__=1")
}

func TestStandard(t *testing.T) {
	for flag, want := range map[string]string{
		"-std=c99": "c99", "-std=gnu++2b": "c++2b", "--std=c++17": "c++17", "-std=iso9899:1999": "c99", "-std=c++99": "",
	} {
		std, ok := standard(flag, false)
		assert.True(t, ok, flag)
		assert.Equal(t, want, std, flag)
	}

	for _, flag := range []string{"-std:c11", "-stdlib=libc++"} {
		_, ok := standard(flag, false)
		assert.False(t, ok, flag)
	}
}

func TestTarget(t *testing.T) {
	mac := target{os: "darwin", arch: "arm64"}

	tests := []struct {
		name     string
		args     []string
		host     target
		want     target
		platform string
		macros   []string
		not      []string
	}{
		{name: "host", args: []string{"gcc"}, host: linux, want: linux, macros: []string{"__linux__=1", "__x86_64__=1", "__LP64__=1"}},
		{name: "mac", args: []string{"clang"}, host: mac, want: mac, macros: []string{"__APPLE__=1", "__aarch64__=1"}},
		{name: "arch", args: []string{"clang", "-arch", "x86_64"}, host: mac, want: target{"darwin", "amd64"}, macros: []string{"__x86_64__=1"}},
		{name: "m32", args: []string{"gcc", "-m32"}, host: linux, want: target{"linux", "386"}, platform: "unix32",
			macros: []string{"__i386__=1"}, not: []string{"__LP64__=1"}},
		{name: "m64", args: []string{"gcc", "-m64"}, host: target{"linux", "386"}, want: linux, platform: "unix64"},
		{name: "compiler prefix", args: []string{"ccache", "/opt/aarch64-linux-gnu-gcc-13"}, host: mac, want: target{"linux", "arm64"}, platform: "unix64"},
		{name: "mingw", args: []string{"x86_64-w64-mingw32-g++.exe"}, host: linux, want: target{"windows", "amd64"}, platform: "win64",
			macros: []string{"_WIN32=1", "_WIN64=1", "__MINGW32__=1"}, not: []string{"__LP64__=1", "__linux__=1"}},
		{name: "bare metal", args: []string{"arm-none-eabi-gcc"}, host: linux, want: target{"", "arm"}, platform: "unix32",
			macros: []string{"__arm__=1"}, not: []string{"__linux__=1"}},
		{name: "no triple", args: []string{"my-own-gcc"}, host: linux, want: linux},
		{name: "target flag", args: []string{"clang", "--target=i686-pc-windows-msvc"}, host: linux, want: target{"windows", "386"},
			platform: "win32A", macros: []string{"_WIN32=1"}, not: []string{"_WIN64=1", "__MINGW32__=1"}},
		{name: "separate target flag", args: []string{"clang", "-target", "riscv64-linux-gnu"}, host: mac, want: target{"linux", ""}},
		{name: "cl", args: []string{`C:\VS\cl.exe`}, host: target{"windows", "amd64"}, want: target{"windows", "amd64"},
			macros: []string{"_MSC_VER=1930", "_M_X64=100"}, not: []string{"__GNUC__=4", "__MINGW32__=1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := compdb.Entry{Directory: "/d", File: "a.c", Arguments: append(tt.args, "a.c")}

			got := targetOf(&e, userArgs(&e), tt.host)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.platform, got.platform(tt.host))

			macros := got.macros(&e)
			assert.Subset(t, macros, tt.macros)

			for _, m := range tt.not {
				assert.NotContains(t, macros, m)
			}
		})
	}
}
