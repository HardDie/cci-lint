//go:build integration

package clangformat

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

func TestIntegration(t *testing.T) {
	const (
		ugly   = "int  a ;\n"
		pretty = "int a;\n"
	)

	dir := filepath.Join(t.TempDir(), "with space")

	write := func(name, content string) string {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))

		return p
	}

	for name, content := range map[string]string{
		"styled/.clang-format":        "BasedOnStyle: LLVM\nIndentWidth: 3\nAllowShortFunctionsOnASingleLine: None\n",
		"styled/.clang-format-ignore": "ignored/*\n",
		"broken/.clang-format":        "Bogus: 1\n",
		"other/style":                 "BasedOnStyle: LLVM\n",
	} {
		write(name, content)
	}

	lc := &linter.Context{
		BaseDir: dir, Pool: toolrun.NewPool(0),
		Tools: map[string]tools.Program{formatterName: tooltest.Program(t, formatterName)},
	}

	tests := []struct {
		name, file, src string
		settings        *config.ClangFormatSettings
		want, wantErr   string
	}{
		{name: "nearest file", file: "styled/sub/a.c", src: "int f(){return 1  ;\n}\n", want: "int f() {\n   return 1;\n}\n"},
		{name: "CRLF", file: "styled/a.c", src: "int  a ;\r\nint  b ;\r\n", want: "int a;\r\nint b;\r\n"},
		{name: "no final newline", file: "styled/a.c", src: "int  a ;", want: "int a;"},
		{name: "only spaces", file: "styled/a.c", src: "  ", want: "  "},
		{name: "ignored", file: "styled/ignored/a.c", src: ugly, want: ugly},
		{
			name: "C++ header", file: "styled/a.h", src: "template<class T>\nclass  X  {};\n",
			want: "template <class T> class X {};\n",
		},
		{name: "C header", file: "styled/a.h", src: "int  new ;\nint  f(int class) ;\n", want: "int new;\nint f(int class);\n"},
		{name: "no file", file: "a.c", src: ugly, want: ugly},
		{
			name: "no file, fallback", file: "a.c", src: ugly, want: pretty,
			settings: &config.ClangFormatSettings{Style: "file", FallbackStyle: "LLVM"},
		},
		{
			name: "relative style file", file: "a.c", src: ugly, want: pretty,
			settings: &config.ClangFormatSettings{Style: "file:other/style", FallbackStyle: "none"},
		},
		{
			name: "inline style", file: "a.c", src: "int f() { return 1; }\n", want: "int f() {\n     return 1;\n}\n",
			settings: &config.ClangFormatSettings{
				Style: "{BasedOnStyle: LLVM, IndentWidth: 5, AllowShortFunctionsOnASingleLine: None}", FallbackStyle: "none",
			},
		},
		{name: "broken file", file: "broken/a.c", src: ugly, wantErr: "unknown key 'Bogus'"},
		{
			name: "bad style", file: "a.c", src: ugly, wantErr: "clang-format failed with exit code 1: Invalid value for -style",
			settings: &config.ClangFormatSettings{Style: "Nope", FallbackStyle: "none"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := write(tt.file, tt.src) // .clang-format-ignore works only for files that exist

			got, err := New(tt.settings).Format(t.Context(), lc, file, []byte(tt.src))
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))
		})
	}
}
