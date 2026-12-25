package compdb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithoutPrecompiled(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "p.h.gch"), nil, 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "q.h.gch"), 0o750)) // gcc: one file per set of flags
	require.NoError(t, os.WriteFile(filepath.Join(dir, "r.h.pch"), nil, 0o600))

	for _, tt := range []struct {
		name       string
		args, want []string
	}{
		{name: "none", args: []string{"cc", "-include", "a.h", "x.c"}},
		{name: "gch", args: []string{"cc", "-include", "a.h", "-include", "p.h", "-c", "x.c"}, want: []string{"cc", "-Xclang", "-include", "-Xclang", "a.h", "-Xclang", "-include", "-Xclang", "p.h", "-c", "x.c"}},
		{name: "directory", args: []string{"cc", "-include", "q.h", "--", "-include"}, want: []string{"cc", "-Xclang", "-include", "-Xclang", "q.h", "--", "-include"}},
		{name: "absolute", args: []string{"cc", "-include", filepath.Join(dir, "r.h")}, want: []string{"cc", "-Xclang", "-include", "-Xclang", filepath.Join(dir, "r.h")}},
		{name: "for cc1 already", args: []string{"cc", "-Xclang", "-include", "-Xclang", "p.h", "x.c"}},
		{name: "no value", args: []string{"cc", "x.c", "-include"}},
		{name: "clang-cl", args: []string{"clang-cl", "-include", "p.h", "x.c"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want == nil {
				tt.want = tt.args
			}

			e := Entry{Directory: dir, File: "x.c", Arguments: tt.args}
			got := e.WithoutPrecompiled()
			assert.Equal(t, tt.want, got.Arguments)
			assert.Equal(t, tt.args, e.Arguments)
		})
	}
}
