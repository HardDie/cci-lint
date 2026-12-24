package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func TestCompdbWrap_Errors(t *testing.T) {
	project(t, map[string]string{"compile_commands.json": "[]"})

	tests := []struct {
		args    []string
		wantErr string
	}{
		{args: nil, wantErr: "requires at least 1 arg"},
		{args: []string{"--method=magic", "--", "make"}, wantErr: `unknown method "magic"`},
		{args: []string{"--", "no-such-command", "-j8"}, wantErr: "no-such-command"},
		{args: []string{"no-such-command", "-j8"}, wantErr: "no-such-command"},
		{args: []string{"-o", "none/x.json", "--", "make"}, wantErr: "none"},
	}

	for _, tt := range tests {
		code, out, errOut := run(append([]string{"compdb", "wrap"}, tt.args...)...)
		assert.Equal(t, exitcodes.Failure, code, tt.args)
		assert.Contains(t, errOut, tt.wantErr)
		assert.Empty(t, out)
	}
}
