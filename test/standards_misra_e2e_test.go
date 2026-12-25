//go:build e2e && integration

package test

import (
	"io/fs"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// All of the misra-c-2012 preset, with the real cppcheck and its addon.
func TestExternal_PresetMisra(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skipf("the addon of cppcheck needs Python 3: %v", err)
	}

	dir := copyProject(t, "misra-c-2012")
	before := allFiles(t, dir)

	r := runBinary(t, dir, userEnv, "run", "src/counter.c", "src/counter.h", "src/main.c")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = runBinary(t, dir, userEnv, "run")
	assert.Equal(t, 1, r.code, r.stderr)

	for _, want := range []string{
		"src/bad.c:5:19: Zero in front of a number makes it octal (misra-c2012-7.1) [MISRA C:2012 7.1]",
		"Structured code has no jumps (misra-c2012-15.1) [MISRA C:2012 15.1]",
		"Somebody forgot this macro (misra-c2012-2.5) [MISRA C:2012 2.5]",
		"MISRA rule 15.6 (misra-c2012-15.6) [MISRA C:2012 15.6]", // not in the file with the texts
		"[MISRA C:2012 Dir 4.10]",
	} {
		assert.Contains(t, r.stdout, want)
	}

	assert.Regexp(t, `src/bad\.c:14:.*\(-W.*\) \[MISRA C:2012 1\.2`, r.stdout, "from the compiler")
	assert.NotContains(t, r.stdout, "src/counter")
	assert.NotContains(t, r.stdout, "src/main.c")
	assert.Equal(t, before, allFiles(t, dir), "nothing is written into the project")
}

func allFiles(t *testing.T, dir string) []string {
	t.Helper()

	var res []string

	require.NoError(t, filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		res = append(res, path)
		return err
	}))

	return res
}
