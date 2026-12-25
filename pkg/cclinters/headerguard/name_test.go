package headerguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccanalysis/analysistest"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestNameTestdata(t *testing.T) {
	a := New(&config.HeaderGuardSettings{Style: config.HeaderGuardAny, Name: "{{PATH}}"})
	analysistest.Run(t, filepath.Join("testdata", "name"), a)
}

func TestName(t *testing.T) {
	roots := []string{"./include/", "src", "src/net", "lib/a/../b"}

	for _, tt := range []struct {
		template string
		roots    []string
		file     string
		want     string
	}{
		{"{{PATH}}", nil, "src/net/tcp-ip.h", "SRC_NET_TCP_IP_H"},
		{"{{PATH}}_", nil, "a_b.h", "A_B_H_"},
		{"{{FILE}}", nil, "src/net/tcp-ip.h", "TCP_IP_H"},
		{"P_{{PATH}}_{{FILE}}", nil, "src/a.h", "P_SRC_A_H_A_H"},
		{"{{PATH}}", nil, "é/3d ı.h", "__3D___H"},
		{"{{PATH}}", nil, "3d.h", "3D_H"},
		{"{{PATH}}", nil, "..a/b.h", "__A_B_H"},
		{"SAME", nil, "a.h", "SAME"},
		{"", roots, "include/a.h", ""},

		{"{{PATH}}", roots, "include/x/a.h", "X_A_H"},
		{"{{PATH}}", roots, "includes/a.h", "INCLUDES_A_H"},
		{"{{PATH}}", roots, "x/include/a.h", "X_INCLUDE_A_H"},
		{"{{PATH}}", roots, "src/a.h", "A_H"},
		{"{{PATH}}", roots, "src/net/a.h", "A_H"},
		{"{{PATH}}", roots, "src/network/a.h", "NETWORK_A_H"},
		{"{{PATH}}", roots, "lib/b/a.h", "A_H"},
		{"{{PATH}}", []string{"."}, "src/a.h", "SRC_A_H"},

		{"{{PATH}}", []string{".."}, "../other/a.h", "A_H"},
		{"{{PATH}}", nil, "../other/a.h", "A_H"},
	} {
		n := newNamer(&config.HeaderGuardSettings{Name: tt.template, Roots: tt.roots})
		base := t.TempDir()
		assert.Equal(t, tt.want, n.name(base, filepath.Join(base, filepath.FromSlash(tt.file))), tt)
	}
}

func TestNameInSubdirectory(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "include", "net", "tcp.h")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("// c\n#ifndef TCP_H\n#define TCP_H\nint a;\n#endif\n"), 0o600))

	a := New(&config.HeaderGuardSettings{Style: config.HeaderGuardAny, Name: "{{PATH}}", Roots: []string{"include"}})
	issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}, BaseDir: dir})
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t, "include guard 'TCP_H' should be 'NET_TCP_H'", issues[0].Text)
	assert.Equal(t, 2, issues[0].Pos.Line)
	assert.Equal(t, 1, issues[0].Pos.Column)
}

func TestNameAndStyle(t *testing.T) {
	const (
		guard = "#ifndef BAR_H\n#define BAR_H\nint a;\n#endif\n"
		name  = "include guard 'BAR_H' should be 'FOO_H'"
	)

	for _, tt := range []struct {
		style, src string
		want       []string
	}{
		{config.HeaderGuardAny, guard, []string{name}},
		{config.HeaderGuardAny, "#pragma once\n" + guard, []string{name}},
		{config.HeaderGuardAny, "#pragma once\nint a;\n", nil},
		{config.HeaderGuardAny, "#pragma once\n#ifndef MAX\n#define MAX 10\n#endif\n", nil},
		{config.HeaderGuardAny, "int a;\n", []string{"no include guard"}},
		{config.HeaderGuardAny, guard + "int b;\n", []string{"code after the include guard 'BAR_H'", name}},
		{config.HeaderGuardIfndef, guard, []string{name}},
		{config.HeaderGuardPragmaOnce, "#pragma once\n" + guard, []string{name}},
		{config.HeaderGuardPragmaOnce, guard, []string{"include guard 'BAR_H' instead of #pragma once"}},
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "foo.h")
		require.NoError(t, os.WriteFile(path, []byte(tt.src), 0o600))

		a := New(&config.HeaderGuardSettings{Style: tt.style, Name: "{{PATH}}"})
		issues, err := ccanalysis.NewLinter(a).Run(t.Context(), &linter.Context{Files: []string{path}, BaseDir: dir})
		require.NoError(t, err)

		var got []string
		for _, i := range issues {
			got = append(got, i.Text)
		}

		assert.ElementsMatch(t, tt.want, got, strings.TrimSpace(tt.src))
	}
}
