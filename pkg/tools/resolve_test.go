package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
)

func toolConfig(tool config.Tool) *config.Config {
	cfg := config.NewDefault()
	cfg.Tools.ByName = map[string]config.Tool{"clang-tidy": tool}

	return cfg
}

// newManifest has a clang-tidy with the files for this platform and a tool without builds.
func newManifest(files ...File) *Manifest {
	b := Build{Bin: "tool.exe", Files: files}

	return &Manifest{Tools: map[string]Tool{
		"clang-tidy": {Versions: []Version{
			{Version: "23.1.8", Release: "23.1.8-2", Builds: map[string]Build{runtime.GOOS + "/" + runtime.GOARCH: b}},
			{Version: "22.1.8", Release: "22.1.8", Builds: map[string]Build{"plan9/arm": b}},
		}},
		"cppcheck": {},
	}}
}

func TestResolver_Managed(t *testing.T) {
	srv := newServer(t, map[string][]byte{"/tool": []byte("program")})
	m := newManifest(srv.file("/tool", "", "tool.exe"))

	tests := []struct {
		name string
		tool string
		cfg  config.Tool
		want Program
		err  string
	}{
		{
			name: "missing", tool: "clang-tidy",
			want: Program{Wanted: "23.1.8", Status: StatusMissing}, err: `run "cci-lint doctor --install"`,
		},
		{
			name: "version that is not pinned", tool: "clang-tidy", cfg: config.Tool{Version: "19"},
			want: Program{Wanted: "19", Status: StatusError}, err: "available: 23.1.8, 22.1.8",
		},
		{
			name: "no build for the platform", tool: "clang-tidy", cfg: config.Tool{Version: "22"},
			want: Program{Wanted: "22.1.8", Status: StatusUnsupported}, err: `available: plan9/arm; install it yourself and set "source: system" in tools.clang-tidy`,
		},
		{
			name: "no builds at all", tool: "cppcheck",
			want: Program{Status: StatusUnsupported}, err: `no managed builds yet; install it yourself and set "source: system" in tools.cppcheck`,
		},
		{name: "unknown tool", tool: "gcc", want: Program{Status: StatusError}, err: `unknown tool "gcc"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStore(t)
			r := NewResolver(m, s, toolConfig(tt.cfg), "")

			got := r.Resolve(t.Context(), tt.tool)
			require.ErrorContains(t, got.Err, tt.err)
			assert.False(t, got.Usable())

			got.Err = nil
			tt.want.Name, tt.want.Source = tt.tool, config.SourceManaged
			assert.Equal(t, tt.want, got)

			assert.NoDirExists(t, s.Dir())
			assert.Zero(t, srv.requests.Load())
		})
	}
}

func TestResolver_Install(t *testing.T) {
	srv := newServer(t, map[string][]byte{"/tool": []byte("program")})
	s := newStore(t)
	r := NewResolver(newManifest(srv.file("/tool", "", "tool.exe")), s, config.NewDefault(), "")

	var lines []string

	r.OnDownload = func(p Program, f File) { lines = append(lines, p.Name+" "+p.Wanted+" "+f.URL) }

	want := Program{
		Name: "clang-tidy", Source: config.SourceManaged, Wanted: "23.1.8", Found: "23.1.8",
		Path: filepath.Join(s.ReleaseDir("clang-tidy", "23.1.8-2"), "tool.exe"), Status: StatusOK,
	}

	for range 2 {
		assert.Equal(t, want, r.Install(t.Context(), "clang-tidy"))
		assert.Equal(t, want, r.Resolve(t.Context(), "clang-tidy"))
	}

	assert.Equal(t, []string{"clang-tidy 23.1.8 " + srv.URL + "/tool"}, lines)
	assert.Equal(t, StatusUnsupported, r.Install(t.Context(), "cppcheck").Status)

	// The program is intact, but it is not one for this machine.
	got := r.Check(t.Context(), want)
	assert.Equal(t, StatusError, got.Status)
	assert.Equal(t, want.Path, got.Path)
	require.ErrorIs(t, got.Err, ErrCantRun)
}

func TestResolver_Install_Mismatch(t *testing.T) {
	srv := newServer(t, map[string][]byte{"/tool": []byte("changed")})
	s := newStore(t)
	r := NewResolver(newManifest(newFile(srv.URL+"/tool", []byte("program"), "", "tool.exe")), s, config.NewDefault(), "")

	got := r.Install(t.Context(), "clang-tidy")
	assert.Equal(t, StatusError, got.Status)
	assert.Empty(t, got.Path)

	var mismatch *MismatchError
	require.ErrorAs(t, got.Err, &mismatch)
	assert.Equal(t, StatusMissing, r.Resolve(t.Context(), "clang-tidy").Status)
}

func TestResolver_Check(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)

	data, err := os.ReadFile(self)
	require.NoError(t, err)

	srv := newServer(t, map[string][]byte{"/tool": data})
	r := NewResolver(newManifest(srv.file("/tool", "", "tool.exe")), newStore(t), config.NewDefault(), "")
	p := r.Install(t.Context(), "clang-tidy")
	require.NoError(t, p.Err)

	t.Setenv(envFakeOutput, "LLVM version 23.1.8\n")
	assert.Equal(t, p, r.Check(t.Context(), p))

	t.Setenv(envFakeOutput, "LLVM version 23.1.7\n")

	got := r.Check(t.Context(), p)
	assert.Equal(t, StatusWarning, got.Status)
	assert.Equal(t, "23.1.7", got.Found)
}

func TestResolver_Local(t *testing.T) {
	dir := t.TempDir()
	path := installFake(t, dir, "clang-tidy", "")
	t.Setenv("PATH", dir)

	tests := []struct {
		name   string
		output string
		cfg    config.Tool
		want   Program
		err    string
	}{
		{
			name: "system, any version", output: "LLVM version 18.1.3\n", cfg: config.Tool{Source: config.SourceSystem},
			want: Program{Found: "18.1.3", Path: path, Status: StatusOK},
		},
		{
			name: "system, matching version", output: "LLVM version 18.1.3\n",
			cfg:  config.Tool{Source: config.SourceSystem, Version: "18"},
			want: Program{Wanted: "18", Found: "18.1.3", Path: path, Status: StatusOK},
		},
		{
			name: "system, other version", output: "LLVM version 18.1.3\n",
			cfg:  config.Tool{Source: config.SourceSystem, Version: "23"},
			want: Program{Wanted: "23", Found: "18.1.3", Path: path, Status: StatusWarning},
			err:  "found version 18.1.3, want 23",
		},
		{
			name: "path relative to the working directory", output: "LLVM version 18.1.3\n",
			cfg:  config.Tool{Source: config.SourcePath, Path: filepath.Base(path)},
			want: Program{Found: "18.1.3", Path: path, Status: StatusOK},
		},
		{
			name: "unknown version", output: "hello\n", cfg: config.Tool{Source: config.SourcePath, Path: path},
			want: Program{Path: path, Status: StatusWarning}, err: "no version recognized",
		},
		{
			name: "path not found", cfg: config.Tool{Source: config.SourcePath, Path: "nope"},
			want: Program{Path: filepath.Join(dir, "nope"), Status: StatusError}, err: "not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(envFakeOutput, tt.output)

			s := newStore(t)
			r := NewResolver(newManifest(), s, toolConfig(tt.cfg), dir)

			// Install and Check change nothing for these sources.
			for _, got := range []Program{
				r.Resolve(t.Context(), "clang-tidy"),
				r.Check(t.Context(), r.Install(t.Context(), "clang-tidy")),
			} {
				if tt.err != "" {
					require.ErrorContains(t, got.Err, tt.err)
				} else {
					require.NoError(t, got.Err)
				}

				assert.Equal(t, tt.want.Status != StatusError, got.Usable())

				got.Err = nil
				tt.want.Name, tt.want.Source = "clang-tidy", tt.cfg.Source
				assert.Equal(t, tt.want, got)
			}

			assert.NoDirExists(t, s.Dir())
		})
	}

	t.Setenv("PATH", t.TempDir())

	got := NewResolver(newManifest(), newStore(t), toolConfig(config.Tool{Source: config.SourceSystem}), dir).
		Resolve(t.Context(), "clang-tidy")
	assert.Equal(t, StatusError, got.Status)
	require.ErrorIs(t, got.Err, ErrNotFound)
}

func TestResolver_Canceled(t *testing.T) {
	srv := newServer(t, map[string][]byte{"/tool": []byte("program")})
	r := NewResolver(newManifest(srv.file("/tool", "", "tool.exe")), newStore(t), config.NewDefault(), "")

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, r.Install(ctx, "clang-tidy").Err, context.Canceled)
	assert.Equal(t, StatusMissing, r.Resolve(t.Context(), "clang-tidy").Status)
}
