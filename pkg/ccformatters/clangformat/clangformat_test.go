package clangformat

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
)

func TestFormat(t *testing.T) {
	broken := errors.New("no such program")

	tests := []struct {
		name    string
		src     string
		out     toolrun.Output
		err     error
		want    string
		wantErr string
	}{
		{name: "formatted", src: "int  a;", out: toolrun.Output{Stdout: []byte("int a;")}, want: "int a;"},
		{name: "warning", src: "a", out: toolrun.Output{Stdout: []byte("b"), Stderr: []byte("warning: x")}, want: "b"},
		{name: "ignored in old versions", src: "int  a;", want: "int  a;"},
		{
			name: "bad style", src: "a", out: toolrun.Output{ExitCode: 1, Stderr: []byte("Invalid value for -style\n")},
			wantErr: "clang-format failed with exit code 1: Invalid value for -style",
		},
		{name: "does not start", src: "a", err: broken, wantErr: "no such program"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got toolrun.Cmd

			lc := &linter.Context{
				BaseDir: "/base", Pool: toolrun.NewPool(1),
				Tools: map[string]tools.Program{"clang-format": {Path: "/bin/cf"}},
			}
			lc.Pool.Exec = func(_ context.Context, cmd toolrun.Cmd) (*toolrun.Output, error) {
				got = cmd
				return &tt.out, tt.err
			}

			f := New(&config.ClangFormatSettings{Style: "LLVM", FallbackStyle: "GNU"})

			res, err := f.Format(context.Background(), lc, "/a b.c", []byte(tt.src))
			assert.Equal(t, toolrun.Cmd{
				Path: "/bin/cf", Args: []string{"--assume-filename=/a b.c", "--style=LLVM", "--fallback-style=GNU"},
				Dir: "/base", Stdin: []byte(tt.src),
			}, got)

			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, string(res))
		})
	}
}

func TestDefaults(t *testing.T) {
	f := New(nil)
	assert.Equal(t, "file", f.style)
	assert.Equal(t, "none", f.fallback)
	assert.Equal(t, "clang-format", f.Name())
	assert.NotEmpty(t, f.Desc())
	assert.Equal(t, []string{"clang-format"}, f.Tools())

	// An empty file needs no tool.
	res, err := f.Format(context.Background(), nil, "/a.c", nil)
	require.NoError(t, err)
	assert.Empty(t, res)
}
