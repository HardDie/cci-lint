package ccwrap

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// describe renders entries as "file > output: arguments".
func describe(dir string, args []string) []string {
	res := []string{}
	for _, e := range parseCall(dir, args) {
		res = append(res, e.File+" > "+e.Output+": "+strings.Join(e.Arguments, " "))
	}

	return res
}

func TestParseCall(t *testing.T) {
	tests := []struct {
		args string
		want []string
	}{
		// gcc and clang: calls that compile.
		{args: "gcc -c a.c", want: []string{"a.c > a.o: gcc -c a.c"}},
		{args: "gcc -c src/a.c -o obj/a.o", want: []string{"src/a.c > obj/a.o: gcc -c src/a.c -o obj/a.o"}},
		{args: "gcc -c a.C -oobj/a.o", want: []string{"a.C > obj/a.o: gcc -c a.C -oobj/a.o"}},
		{args: "gcc -MD -MF a.d -MT x.c -c a.c", want: []string{"a.c > a.o: gcc -MD -MF a.d -MT x.c -c a.c"}},
		{args: "gcc -S a.c", want: []string{"a.c > : gcc -S a.c"}},
		{args: "gcc -fsyntax-only a.c", want: []string{"a.c > : gcc -fsyntax-only a.c"}},
		{args: "g++ a.cpp b.o c.cc -lm -o app", want: []string{"a.cpp > app: g++ a.cpp b.o -lm -o app", "c.cc > app: g++ b.o c.cc -lm -o app"}},
		{args: "gcc -c a.c b.c", want: []string{"a.c > a.o: gcc -c a.c", "b.c > b.o: gcc -c b.c"}},
		{args: "clang -c -- a.c", want: []string{"a.c > a.o: clang -c -- a.c"}},

		// The value of an option is not a source.
		{args: "gcc -o x.c -include a.c -I b.c -c main.c", want: []string{"main.c > x.c: gcc -o x.c -include a.c -I b.c -c main.c"}},
		{args: "clang -Xclang x.c -MJ y.c -c a.c", want: []string{"a.c > a.o: clang -Xclang x.c -MJ y.c -c a.c"}},

		// The language wins over the extension.
		{args: "gcc -x c -c a.txt", want: []string{"a.txt > a.o: gcc -x c -c a.txt"}},
		{args: "gcc -xc++ -c a.inc -x none b.inc", want: []string{"a.inc > a.o: gcc -xc++ -c a.inc -x none b.inc"}},
		{args: "gcc -x assembler -c a.c", want: []string{}},
		{args: "gcc -x c++-header -c a.hpp -o a.gch", want: []string{}},
		{args: "icpx -xHost -c a.cpp", want: []string{"a.cpp > a.o: icpx -xHost -c a.cpp"}},

		// Calls that compile nothing.
		{args: "gcc", want: []string{}},
		{args: "gcc a.o b.o -o a.c", want: []string{}},
		{args: "gcc --version", want: []string{}},
		{args: "gcc -E a.c", want: []string{}},
		{args: "gcc -MM a.c", want: []string{}},
		{args: "gcc -x c -c - -o a.o", want: []string{}},
		{args: "gcc -c a.S b.m a.h", want: []string{}},
		{args: "gcc -o", want: []string{}},

		// cl and clang-cl.
		{args: "cl /nologo /c a.c", want: []string{"a.c > a.obj: cl /nologo /c a.c"}},
		{args: `cl.exe -c src\a.cpp /Foobj\`, want: []string{`src\a.cpp > obj\a.obj: cl.exe -c src\a.cpp /Foobj\`}},
		{args: "clang-cl /c /Fo:x.obj a.c", want: []string{"a.c > x.obj: clang-cl /c /Fo:x.obj a.c"}},
		{args: "cl /c /Tc a.x /Tpb.y", want: []string{"a.x > a.obj: cl /c /Tc a.x", "b.y > b.obj: cl /c /Tpb.y"}},
		{args: "cl /c /TP a.x", want: []string{"a.x > a.obj: cl /c /TP a.x"}},
		{args: "cl /FI pre.c /D x.c /c a.c", want: []string{"a.c > a.obj: cl /FI pre.c /D x.c /c a.c"}},
		{args: "cl a.c /link b.c", want: []string{"a.c > a.obj: cl a.c /link b.c"}},
		{args: "clang-cl-18 /c -- /src/a.c", want: []string{"/src/a.c > a.obj: clang-cl-18 /c -- /src/a.c"}},
		{args: "clang --driver-mode=cl /Zs a.c", want: []string{"a.c > : clang --driver-mode=cl /Zs a.c"}},
		{args: "cl /EP a.c", want: []string{}},
		{args: "cl a.obj /link", want: []string{}},
		{args: "cl /c /Tc", want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			if strings.HasPrefix(tt.args, "cl.exe") && exeSuffix() == "" {
				tt.args = strings.Replace(tt.args, "cl.exe", "cl", 1)
				tt.want[0] = strings.Replace(tt.want[0], "cl.exe", "cl", 1)
			}

			assert.Equal(t, tt.want, describe("/p", strings.Fields(tt.args)))
		})
	}
}

func TestParseCall_ResponseFile(t *testing.T) {
	t.Chdir(t.TempDir())

	utf16LE := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune(`/c "my dir\a.c"`)) {
		utf16LE = binary.LittleEndian.AppendUint16(utf16LE, u)
	}

	for name, content := range map[string]string{
		"args.rsp":   "-DX=\"a b\"\n-c @nested.rsp",
		"nested.rsp": "a.c",
		"self.rsp":   "@self.rsp",
		"msvc.rsp":   string(utf16LE),
	} {
		require.NoError(t, os.WriteFile(name, []byte(content), 0o600))
	}

	assert.Equal(t, []string{"a.c > a.o: gcc -DX=a b -c a.c"}, describe("/p", []string{"gcc", "@args.rsp"}))
	assert.Equal(t, []string{`my dir\a.c > a.obj: cl /c my dir\a.c`}, describe("/p", []string{"cl", "@msvc.rsp"}))
	assert.Equal(t, []string{"a.c > a.o: gcc @missing.rsp -c a.c"}, describe("/p", []string{"gcc", "@missing.rsp", "-c", "a.c"}))
	assert.Empty(t, describe("/p", []string{"gcc", "@self.rsp"}))
}

func TestCompilerName(t *testing.T) {
	for _, name := range []string{"cc", "c++", "gcc-13", "g++", "clang++-18", "arm-none-eabi-gcc", "x86_64-w64-mingw32-g++-14.2.0", "cl", "clang-cl", "ccache"} {
		assert.True(t, compilerName.MatchString(name), name)
	}

	for _, name := range []string{"gcc-ar", "clang-tidy", "clangd", "clang-format-18", "ld", "gccgo", "cclint"} {
		assert.False(t, compilerName.MatchString(name), name)
	}
}

func TestCompilerIndex(t *testing.T) {
	assert.Equal(t, 0, compilerIndex([]string{"gcc", "ccache"}))
	assert.Equal(t, 1, compilerIndex([]string{filepath.Join("bin", "ccache"), "gcc", "-m32"}))
	assert.Equal(t, 2, compilerIndex([]string{"ccache", "distcc", "gcc"}))
	assert.Equal(t, 0, compilerIndex([]string{"ccache"}))
}
