package toolrun

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/compdb"
	"github.com/HardDie/cci-lint/pkg/logutils"
)

const crossGCC = "aarch64-linux-gnu-gcc"

// crossProject has a cross compiler in tc/bin that lists the given directories.
func crossProject(t *testing.T, list ...string) (dir string, c *Cross, cmds *[]Cmd, log *bytes.Buffer) {
	t.Helper()

	dir = t.TempDir()
	log, cmds = &bytes.Buffer{}, &[]Cmd{}

	bin := filepath.Join(dir, "tc", "bin")
	require.NoError(t, os.MkdirAll(bin, 0o750))

	for _, name := range []string{crossGCC, "aarch64-linux-gnu-g++", "xtensa-esp32-elf-gcc", "gcc"} {
		for _, ext := range []string{"", ".exe"} {
			require.NoError(t, os.WriteFile(filepath.Join(bin, name+ext), nil, 0o700)) //nolint:gosec // a program
		}
	}

	c = NewCross(logutils.NewStderrLog(log, true))
	c.Exec = func(_ context.Context, cmd Cmd) (*Output, error) {
		*cmds = append(*cmds, cmd)

		text := "Target: aarch64-none-linux-gnu\ngcc version 13.3.1\n#include \"...\" search starts here:\n#include <...> search starts here:\n"

		if !strings.Contains(strings.Join(cmd.Args, " "), "-nostdinc ") {
			for _, d := range list {
				text += " " + filepath.ToSlash(dir) + "/" + d + "\n"
			}
		}

		return &Output{Stderr: []byte(text + "End of search list.\n")}, nil
	}

	return dir, c, cmds, log
}

func TestCross_ForClang(t *testing.T) {
	const own = "tc/bin/../lib/gcc/aarch64-none-linux-gnu/13.3.1/"

	dir, c, _, log := crossProject(t, "tc/include/c++/13", own+"include", own+"include-fixed", "tc/bin/../libc/usr/include")
	cxx, libc := filepath.Join(dir, "tc", "include", "c++", "13"), filepath.Join(dir, "tc", "libc", "usr", "include")

	gcc := "tc/bin/" + crossGCC
	set := []string{"--target=aarch64-none-linux-gnu", "-nostdlibinc", "-idirafter", libc}

	join := func(parts ...any) []string {
		var res []string

		for _, p := range parts {
			switch p := p.(type) {
			case string:
				res = append(res, strings.Fields(p)...)
			case []string:
				res = append(res, p...)
			}
		}

		return res
	}

	for name, tt := range map[string]struct {
		args string
		want []string
	}{
		"cross":         {gcc + " -isystem s a.c", join(gcc, set, "-isystem s a.c -isystem", []string{cxx})},
		"launcher":      {"ccache " + gcc + " a.c", join("ccache "+gcc, set, "a.c -isystem", []string{cxx})},
		"double dash":   {gcc + " -O2 -- a.c", join(gcc, set, "-O2 -isystem", []string{cxx}, "-- a.c")},
		"nostdinc":      {gcc + " -nostdinc -isystem bsd a.c", join(gcc, "--target=aarch64-none-linux-gnu -nostdinc -isystem bsd a.c")},
		"host":          {"tc/bin/gcc a.c", nil},
		"clang":         {"aarch64-linux-gnu-clang a.c", nil},
		"unknown arch":  {"tc/bin/xtensa-esp32-elf-gcc a.c", nil},
		"has a target":  {gcc + " --target=arm-none-eabi a.c", nil},
		"cl":            {"cl.exe /c a.c", nil},
		"response file": {gcc + " @flags.rsp a.c", nil},
		"not there":     {"none/" + crossGCC + " a.c", nil},
	} {
		t.Run(name, func(t *testing.T) {
			e := compdb.Entry{Directory: dir, File: "a.c", Arguments: strings.Fields(tt.args)}

			want := tt.want
			if want == nil {
				want = e.Arguments
			}

			assert.Equal(t, want, c.ForClang(t.Context(), &e).Arguments)
			assert.Equal(t, strings.Fields(tt.args), e.Arguments, "the entry must stay the same")
		})
	}

	assert.Contains(t, log.String(), "response file @flags.rsp")
	assert.Contains(t, log.String(), "can't ask none/"+crossGCC)
	assert.Equal(t, 2, strings.Count(log.String(), "WARN"))
}

func TestCross_Question(t *testing.T) {
	dir, c, cmds, _ := crossProject(t)

	for _, tt := range []struct{ file, args, want, wantDir string }{
		{"a.c", crossGCC + " -Iinc -DA -I -mdir -mabi=lp64 -std=c11 -O2 a.c", "-E -v -x c -mabi=lp64 -", ""},
		{"b.c", crossGCC + " -mabi=lp64 b.c", "", ""}, // the same question
		{"a.cpp", crossGCC + " a.cpp", "-E -v -x c++ -", ""},
		{"a.c", "aarch64-linux-gnu-g++ -nostdinc++ a.c", "-E -v -x c++ -nostdinc++ -", ""},
		{"a.h", crossGCC + " -x c++-header --sysroot root --specs=nano.specs a.h", "-E -v -x c++ --sysroot root --specs=nano.specs -", dir},
	} {
		*cmds = nil

		e := compdb.Entry{Directory: dir, File: tt.file, Arguments: strings.Fields("tc/bin/" + tt.args)}
		c.ForClang(t.Context(), &e)

		if tt.want == "" {
			assert.Empty(t, *cmds, tt.args)
			continue
		}

		require.Len(t, *cmds, 1, tt.args)
		assert.Equal(t, tt.want, strings.Join((*cmds)[0].Args, " "))
		assert.Equal(t, tt.wantDir, (*cmds)[0].Dir)
	}
}

func TestCross_BadAnswer(t *testing.T) {
	for _, out := range []*Output{
		{ExitCode: 1, Stderr: []byte("no such option")},
		{Stderr: []byte("clang version 20\nTarget: aarch64\n#include <...> search starts here:\nEnd of search list.\n")},
	} {
		dir, c, _, log := crossProject(t)
		calls := 0
		c.Exec = func(context.Context, Cmd) (*Output, error) {
			calls++
			return out, nil
		}

		for range 2 { // one question and one warning for all files
			e := compdb.Entry{Directory: dir, File: "a.c", Arguments: []string{"tc/bin/" + crossGCC, "a.c"}}
			assert.Equal(t, e, c.ForClang(t.Context(), &e))
		}

		assert.Equal(t, 1, calls)
		assert.Equal(t, 1, strings.Count(log.String(), "WARN"), log.String())
	}

	var none *Cross

	e := compdb.Entry{Arguments: []string{crossGCC, "a.c"}}
	assert.Equal(t, e, none.ForClang(t.Context(), &e))
}
