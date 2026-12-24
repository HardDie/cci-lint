package compdb

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEntry_ForCheck(t *testing.T) {
	for name, tt := range map[string]struct{ in, want string }{
		"plain":          {"cc -c a.c", "cc a.c"},
		"outputs":        {"cc -O2 -MMD -MF a.d -MT a.o -c a.c -o a.o", "cc -O2 a.c"},
		"glued output":   {"cc -oa.o -c a.c", "cc a.c"},
		"warnings":       {"cc -Wall -Werror -Werror=format -pedantic-errors a.c", "cc -Wall -Wformat -pedantic a.c"},
		"value is kept":  {"cc -D -c -I -o a.c", "cc -D -c -I -o a.c"},
		"trailing value": {"cc a.c -I", "cc a.c -I"},
		"cmake pch":      {"clang++ -Xclang -include-pch -Xclang x.pch -Xclang -include -Xclang x.hxx a.cc", "clang++ -Xclang -include -Xclang x.hxx a.cc"},
		"emit pch":       {"clang -Xclang -emit-pch -include-pch x.pch a.c", "clang a.c"},
		"side files":     {"clang --serialize-diagnostics a.dia -index-store-path /i a.c", "clang a.c"},
		"separator":      {"cc -c -- -c", "cc -- -c"},
		"cl":             {"cl /nologo /WX /W3 /c /Foa.obj /Yustdafx.h /DX a.c", "cl /nologo /W3 /DX a.c"},
		"clang-cl":       {"clang-cl -c -Werror /FdA.pdb a.c", "clang-cl a.c"},
		"empty":          {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			e := Entry{Directory: "/d", File: "a.c", Output: "a.o", Arguments: strings.Fields(tt.in)}
			got := e.ForCheck()

			assert.Equal(t, tt.want, strings.Join(got.Arguments, " "))
			assert.Equal(t, tt.in, strings.Join(e.Arguments, " "), "the entry must not change")
			assert.Equal(t, "/d", got.Directory)
			assert.Equal(t, "a.c", got.File)
			assert.Empty(t, got.Output)
		})
	}
}

func TestEntry_IsCL(t *testing.T) {
	for args, want := range map[string]bool{
		`C:\VC\CL.exe a.c`: true, "clang-cl-18 a.c": true, "ccache clang-cl a.c": true,
		"clang a.c": false, "clang-clone a.c": false, "gcc cl.c": false,
	} {
		assert.Equal(t, want, (&Entry{Arguments: strings.Fields(args)}).IsCL(), args)
	}
}
