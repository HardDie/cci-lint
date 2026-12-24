package buildsys

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func detect(t *testing.T, goos string, files ...string) []System {
	t.Helper()

	dir := t.TempDir()
	for _, f := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, f), nil, 0o600))
	}

	got, err := Detect(dir, goos)
	require.NoError(t, err)

	return got
}

func codes(s System) []string {
	var res []string
	for _, st := range s.Steps {
		res = append(res, st.Code)
	}

	return res
}

func TestDetect_Commands(t *testing.T) {
	const (
		refresh  = "bazel run @hedron_compile_commands//:refresh_all"
		wrapMake = "cci-lint compdb wrap -- make"
		mj       = "/clang:-MJ$(IntDir)%(Filename).json"
		merge    = "cci-lint compdb merge <IntDir>..."
	)

	tests := []struct {
		name   string
		goos   string
		files  []string
		system string
		marker string
		codes  []string
	}{
		{"cmake", "linux", []string{"CMakeLists.txt"}, "CMake", "CMakeLists.txt",
			[]string{"cmake -S . -B build -DCMAKE_EXPORT_COMPILE_COMMANDS=ON"}},
		{"cmake on windows", "windows", []string{"CMakeLists.txt"}, "CMake", "CMakeLists.txt",
			[]string{"cmake -S . -B build -G Ninja -DCMAKE_EXPORT_COMPILE_COMMANDS=ON"}},
		{"meson", "linux", []string{"meson.build"}, "Meson", "meson.build",
			[]string{"meson setup builddir"}},
		{"xmake", "linux", []string{"xmake.lua"}, "xmake", "xmake.lua",
			[]string{"xmake project -k compile_commands ."}},
		{"bazel module", "linux", []string{"WORKSPACE", "MODULE.bazel"}, "Bazel", "MODULE.bazel",
			[]string{hedronModule, refresh}},
		{"bazel workspace", "linux", []string{"WORKSPACE"}, "Bazel", "WORKSPACE",
			[]string{hedronURL, refresh}},
		{"ninja", "darwin", []string{"build.ninja"}, "Ninja", "build.ninja",
			[]string{"ninja -t compdb > compile_commands.json"}},
		{"ninja on windows", "windows", []string{"build.ninja"}, "Ninja", "build.ninja",
			[]string{`cmd /c "ninja -t compdb > compile_commands.json"`}},
		{"make", "linux", []string{"Makefile"}, "Make", "Makefile",
			[]string{wrapMake}},
		{"gnu makefile wins", "linux", []string{"Makefile", "GNUmakefile"}, "Make", "GNUmakefile",
			[]string{wrapMake}},
		{"autotools from git", "linux", []string{"configure.ac", "Makefile.am"}, "Autotools", "configure.ac",
			[]string{"autoreconf -fi", "./configure", wrapMake}},
		{"autotools from tarball", "windows", []string{"configure"}, "Autotools", "configure",
			[]string{"sh ./configure", wrapMake}},
		{"autotools configured", "linux", []string{"configure.ac", "configure", "Makefile"}, "Autotools", "configure.ac",
			[]string{wrapMake}},
		{"solution", "windows", []string{"a.vcxproj", "My App.sln"}, "MSBuild", "My App.sln",
			[]string{mj, `msbuild "My App.sln" -t:Rebuild -p:PlatformToolset=ClangCL`, merge}},
		{"project only", "windows", []string{"b.vcxproj", "a.vcxproj"}, "MSBuild", "a.vcxproj",
			[]string{mj, `msbuild "a.vcxproj" -t:Rebuild -p:PlatformToolset=ClangCL`, merge}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := detect(t, tt.goos, tt.files...)
			require.Len(t, got, 1)
			assert.Equal(t, tt.system, got[0].Name)
			assert.Equal(t, tt.marker, got[0].Marker)
			assert.Equal(t, tt.codes, codes(got[0]))
		})
	}
}

func TestDetect_Order(t *testing.T) {
	got := detect(t, "linux", "Makefile", "app.sln", "build.ninja", "MODULE.bazel", "xmake.lua", "meson.build", "CMakeLists.txt")

	var names []string
	for _, s := range got {
		names = append(names, s.Name)
	}

	assert.Equal(t, []string{"CMake", "Meson", "xmake", "Bazel", "Ninja", "Make", "MSBuild"}, names)
}

func TestDetect_Nothing(t *testing.T) {
	assert.Empty(t, detect(t, "linux", "main.c", "README.md"))

	// A directory is not a marker.
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "WORKSPACE"), 0o750))

	got, err := Detect(dir, "linux")
	require.NoError(t, err)
	assert.Empty(t, got)

	_, err = Detect(filepath.Join(dir, "missing"), "linux")
	assert.Error(t, err)
}
