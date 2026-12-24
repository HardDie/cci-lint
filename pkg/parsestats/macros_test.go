package parsestats

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseMacro(t *testing.T) {
	tests := []struct {
		spec string
		want Macro
	}{
		{"APIENTRY", Macro{Name: "APIENTRY"}},
		{"ID_INLINE=inline", Macro{Name: "ID_INLINE", Body: "inline"}},
		{"CONST=", Macro{Name: "CONST"}},
		{"ALIGN16(x)=x", Macro{Name: "ALIGN16", Params: []string{"x"}, Body: "x"}},
		{"PAIR( a , b )=a+b", Macro{Name: "PAIR", Params: []string{"a", "b"}, Body: "a+b"}},
		{"NOARGS()=1", Macro{Name: "NOARGS", Params: []string{}, Body: "1"}},
		{"EQ=a=b", Macro{Name: "EQ", Body: "a=b"}},
	}

	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			got, err := ParseMacro(tt.spec)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	for _, bad := range []string{"", "=x", "1X", "A-B", "F(x", "F(1)=x", "F(a,)=a"} {
		_, err := ParseMacro(bad)
		assert.Error(t, err, bad)
	}
}

func macros(t *testing.T, specs ...string) []Macro {
	t.Helper()

	out := make([]Macro, 0, len(specs))

	for _, s := range specs {
		m, err := ParseMacro(s)
		require.NoError(t, err)

		out = append(out, m)
	}

	return out
}

func TestExpandMacros(t *testing.T) {
	ms := macros(t, "APIENTRY", "ID_INLINE=inline", "ALIGN16(x)=x", "PAIR(a,b)=a+b", "NONE()")

	tests := []struct {
		name, src, want string
	}{
		{"object-like", "void APIENTRY f(void);", "void  f(void);"},
		{"body", "ID_INLINE int f() { return 1; }", "inline int f() { return 1; }"},
		{"whole names only", "int APIENTRYX, XAPIENTRY, APIENTRY_;", "int APIENTRYX, XAPIENTRY, APIENTRY_;"},
		{"function-like", "ALIGN16( float v[4] ) = {0};", "float v[4] = {0};"},
		{"nested parens", "ALIGN16(f((1, 2)));", "f((1, 2));"},
		{"two params", "x = PAIR(f(1, 2), 3);", "x = f(1, 2)+3;"},
		{"no params", "NONE() int x;", " int x;"},
		{"name without call", "int ALIGN16;", "int ALIGN16;"},
		{"unclosed call", "ALIGN16(x", "ALIGN16(x"},
		{"string kept", `s = "APIENTRY ID_INLINE";`, `s = "APIENTRY ID_INLINE";`},
		{"char kept", `c = '\'';APIENTRY`, `c = '\'';`},
		{"comments kept", "/* APIENTRY */ // ID_INLINE\nAPIENTRY", "/* APIENTRY */ // ID_INLINE\n"},
		{"directive kept", "#define ID_INLINE inline \\\n APIENTRY\nAPIENTRY", "#define ID_INLINE inline \\\n APIENTRY\n"},
		{"indented directive", "  # ifdef APIENTRY\nAPIENTRY", "  # ifdef APIENTRY\n"},
		{"number suffix", "x = 1e5ID_INLINE;", "x = 1e5ID_INLINE;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed := ExpandMacros([]byte(tt.src), ms)
			assert.Equal(t, tt.want, string(got))
			assert.Equal(t, tt.src != tt.want, changed)
		})
	}
}

func TestExpandMacrosKeepsLines(t *testing.T) {
	ms := macros(t, "DROP(x)", "KEEP(x)=x")

	src := "DROP(a,\n b,\n c)\nKEEP(\n1)\nint z;\n"
	got, changed := ExpandMacros([]byte(src), ms)
	require.True(t, changed)
	assert.Equal(t, strings.Count(src, "\n"), strings.Count(string(got), "\n"))
	assert.True(t, strings.HasSuffix(string(got), "int z;\n"))
}

func TestExpandMacrosNone(t *testing.T) {
	src := []byte("int a;")

	got, changed := ExpandMacros(src, nil)
	assert.False(t, changed)
	assert.Equal(t, src, got)
}
