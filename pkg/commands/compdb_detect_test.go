package commands

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/HardDie/cci-lint/pkg/exitcodes"
)

func TestCompdbDetect(t *testing.T) {
	project(t, map[string]string{"Makefile": ""})

	code, out, errOut := run("compdb", "detect")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.True(t, strings.HasPrefix(out, "Make (found Makefile)\n"), out)
	assert.Contains(t, out, "\n    cci-lint compdb wrap -- make\n")
}

func TestCompdbDetect_Several(t *testing.T) {
	project(t, map[string]string{"build.ninja": "", "CMakeLists.txt": ""})

	code, out, errOut := run("compdb", "detect")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Contains(t, out, "Found 2 build systems, best choice first.\n\nCMake (found CMakeLists.txt)\n")
	assert.Contains(t, out, "\n\nNinja (found build.ninja)\n")
}

func TestCompdbDetect_Directory(t *testing.T) {
	project(t, map[string]string{"sub/meson.build": "", "Makefile": ""})

	code, out, errOut := run("compdb", "detect", "sub/")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.True(t, strings.HasPrefix(out, "Run the commands in sub\n\nMeson (found meson.build)\n"), out)
	assert.NotContains(t, out, "Makefile")
}

func TestCompdbDetect_DatabaseExists(t *testing.T) {
	project(t, map[string]string{
		"build/compile_commands.json":        "[]",
		"sub/meson.build":                    "",
		"sub/builddir/compile_commands.json": "[]",
	})

	// No build system, but the database is all the user needs.
	code, out, errOut := run("compdb", "detect")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.Equal(t, "Database already exists: "+filepath.Join("build", "compile_commands.json")+"\n", out)

	code, out, errOut = run("compdb", "detect", "sub")
	assert.Equal(t, exitcodes.Success, code, errOut)
	assert.True(t, strings.HasPrefix(out, "Database already exists: "+
		filepath.Join("sub", "builddir", "compile_commands.json")+"\n"), out)
	assert.Contains(t, out, "Meson (found meson.build)")
}

func TestCompdbDetect_Errors(t *testing.T) {
	project(t, map[string]string{"a.c": ""})

	tests := []struct {
		name string
		args []string
		want string
	}{
		{"nothing found", nil, "cci-lint compdb synth"},
		{"missing directory", []string{"missing"}, "missing"},
		{"not a directory", []string{"a.c"}, "a.c"},
		{"too many arguments", []string{".", "."}, "at most 1 arg"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out, errOut := run(append([]string{"compdb", "detect"}, tt.args...)...)
			assert.Equal(t, exitcodes.Failure, code)
			assert.Empty(t, out)
			assert.Contains(t, errOut, tt.want)
		})
	}
}
