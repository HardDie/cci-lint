package ccsyntax

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlankConstantConditionals(t *testing.T) {
	cases := []struct {
		name, in, want string
		changed        bool
	}{
		{
			name: "no conditionals",
			in:   "int a;\n",
			want: "int a;\n",
		},
		{
			name: "other conditionals kept",
			in:   "#ifdef X\nint a;\n#else\nint b;\n#endif\n",
			want: "#ifdef X\nint a;\n#else\nint b;\n#endif\n",
		},
		{
			name:    "if 0",
			in:      "a\n#if 0\nb(\n#endif\nc\n",
			want:    "a\n     \n  \n      \nc\n",
			changed: true,
		},
		{
			name:    "if 0 else",
			in:      "#if 0 // old\nb\n#else\nc\n#endif\n",
			want:    "            \n \n     \nc\n      \n",
			changed: true,
		},
		{
			name:    "if 1 else",
			in:      "#if 1\nc\n#else\nb\n#endif\n",
			want:    "     \nc\n     \n \n      \n",
			changed: true,
		},
		{
			name:    "if 0 elif",
			in:      "#if 0\nb\n#elif X\nc\n#endif\n",
			want:    "     \n \n#if   X\nc\n#endif\n",
			changed: true,
		},
		{
			name:    "nested inside if 0",
			in:      "#if 0\n#ifdef X\nb\n#else\nb\n#endif\n#endif\nc\n",
			want:    "     \n        \n \n     \n \n      \n      \nc\n",
			changed: true,
		},
		{
			name:    "if 0 inside live conditional",
			in:      "#ifdef X\n#if 0\nb\n#endif\nc\n#endif\n",
			want:    "#ifdef X\n     \n \n      \nc\n#endif\n",
			changed: true,
		},
		{
			name:    "spaced directive and CRLF",
			in:      "  #  if 0\r\nb\r\n# endif\r\nc\r\n",
			want:    "         \r\n \r\n       \r\nc\r\n",
			changed: true,
		},
		{
			name: "unbalanced endif",
			in:   "#endif\nc",
			want: "#endif\nc",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, changed := BlankConstantConditionals([]byte(tc.in))
			assert.Equal(t, tc.want, string(got))
			assert.Equal(t, tc.changed, changed)
			assert.Len(t, got, len(tc.in))
		})
	}
}

func TestBlankConstantConditionalsRemovesJunkErrors(t *testing.T) {
	src := []byte("int f(void) {\n#if 0\n\tbroken(\n#endif\n\treturn 0;\n}\n")

	blanked, changed := BlankConstantConditionals(src)
	require.True(t, changed)

	tree, err := Parse(C, blanked)
	require.NoError(t, err)
	defer tree.Close()

	assert.False(t, tree.HasError())
}
