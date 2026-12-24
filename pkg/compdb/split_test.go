package compdb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSplitCommand(t *testing.T) {
	tests := []struct {
		name    string
		cmd     string
		windows bool
		want    []string
	}{
		{name: "empty", cmd: " \t"},
		{name: "spaces", cmd: "  cc  -c\ta.c\n", want: []string{"cc", "-c", "a.c"}},
		{name: "double quotes", cmd: `cc "-DA=\"x y\"" "a\b\\c"`, want: []string{"cc", `-DA="x y"`, `a\b\c`}},
		{name: "single quotes", cmd: `cc '-DA="x\y"' ''`, want: []string{"cc", `-DA="x\y"`, ""}},
		{name: "escapes", cmd: `cc -DA=\"x\ y\" a\\b`, want: []string{"cc", `-DA="x y"`, `a\b`}},
		{name: "joined quotes", cmd: `cc -I"my dir"/'sub dir'`, want: []string{"cc", "-Imy dir/sub dir"}},
		{name: "line continuation", cmd: "cc \\\n -c a\\\nb.c", want: []string{"cc", "-c", "ab.c"}},
		{name: "unicode", cmd: `cc "é\é.c"`, want: []string{"cc", `é\é.c`}},

		{name: "windows empty", cmd: " ", windows: true},
		{
			name: "windows paths", windows: true,
			cmd:  `C:\VC\cl.exe /IC:\a\b "/IC:\Program Files\x" \\srv\d\a.c`,
			want: []string{`C:\VC\cl.exe`, `/IC:\a\b`, `/IC:\Program Files\x`, `\\srv\d\a.c`},
		},
		{name: "windows escaped quote", cmd: `cl -DA=\"x\" -DB=\\\"y`, windows: true, want: []string{"cl", `-DA="x"`, `-DB=\"y`}},
		{name: "windows backslashes before a closing quote", cmd: `cl "/IC:\a b\\" c.c`, windows: true, want: []string{"cl", `/IC:\a b\`, "c.c"}},
		{name: "windows doubled quote", cmd: `cl "a""b c" ""`, windows: true, want: []string{"cl", `a"b c`, ""}},
		{name: "windows single quotes", cmd: `cl 'a b'`, windows: true, want: []string{"cl", "'a", "b'"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := splitCommand(tt.cmd, tt.windows)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	for _, cmd := range []string{`cc "a`, `cc 'a`} {
		_, err := splitCommand(cmd, false)
		require.ErrorIs(t, err, errUnterminated, cmd)
	}

	_, err := splitCommand(`cl "a\"`, true)
	require.ErrorIs(t, err, errUnterminated)
}
