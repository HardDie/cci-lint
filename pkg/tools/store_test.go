package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/logutils"
)

func TestOpenStore_Dir(t *testing.T) {
	log := logutils.NewStderrLog(t.Output(), true)
	root := t.TempDir()

	t.Setenv(EnvDir, root+string(filepath.Separator))

	s, err := OpenStore(log)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(root, "clang-tidy", "21.1.8-4", runtime.GOOS+"-"+runtime.GOARCH), s.ReleaseDir("clang-tidy", "21.1.8-4"))

	for _, dir := range []string{"tools", "./tools", "~/tools"} {
		t.Setenv(EnvDir, dir)

		_, err = OpenStore(log)
		require.ErrorContains(t, err, "CCI_LINT_TOOLS_DIR must be an absolute path")
	}

	t.Setenv(EnvDir, "")

	cache, err := os.UserCacheDir()
	require.NoError(t, err)

	s, err = OpenStore(log)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(cache, "cci-lint", "tools", "t", "1", runtime.GOOS+"-"+runtime.GOARCH), s.ReleaseDir("t", "1"))
}

// A release that is not what the manifest wants is not installed, and Install repairs it.
func TestStore_Lookup(t *testing.T) {
	tests := []struct {
		name  string
		spoil func(t *testing.T, dir string)
	}{
		{"empty directory", func(t *testing.T, dir string) {
			require.NoError(t, os.RemoveAll(dir))
			require.NoError(t, os.Mkdir(dir, 0o755))
		}},
		{"a file instead", func(t *testing.T, dir string) {
			require.NoError(t, os.RemoveAll(dir))
			require.NoError(t, os.WriteFile(dir, nil, 0o644))
		}},
		{"no marker", func(t *testing.T, dir string) {
			require.NoError(t, os.Remove(filepath.Join(dir, markerName)))
		}},
		{"another build", func(t *testing.T, dir string) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, markerName), []byte("other"), 0o644))
		}},
		{"no program", func(t *testing.T, dir string) {
			require.NoError(t, os.Remove(filepath.Join(dir, "bin", "tool")))
		}},
		{"cut program", func(t *testing.T, dir string) {
			require.NoError(t, os.Truncate(filepath.Join(dir, "bin", "tool"), 1))
		}},
		{"lost permissions", func(t *testing.T, dir string) {
			if runtime.GOOS == windows {
				t.Skip("no permission bits")
			}

			require.NoError(t, os.Chmod(filepath.Join(dir, "bin", "tool"), 0o644))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newServer(t, map[string][]byte{"/tool": []byte("program")})
			s := newStore(t)
			b := Build{Bin: "bin/tool", Files: []File{srv.file("/tool", "", "bin/tool")}}

			_, ok := s.Lookup("t", "1", b)
			assert.False(t, ok)

			_, err := s.Install(t.Context(), "t", "1", b)
			require.NoError(t, err)

			_, ok = s.Lookup("t", "1", b)
			assert.True(t, ok)

			tt.spoil(t, s.ReleaseDir("t", "1"))

			_, ok = s.Lookup("t", "1", b)
			assert.False(t, ok)

			bin, err := s.Install(t.Context(), "t", "1", b)
			require.NoError(t, err)

			got, ok := s.Lookup("t", "1", b)
			assert.True(t, ok)
			assert.Equal(t, bin, got)
			assert.Empty(t, tempItems(t, s))
		})
	}
}
