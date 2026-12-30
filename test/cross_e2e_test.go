//go:build e2e && integration

package test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeCrossGCC answers like a gcc that has its own C library next to it.
const fakeCrossGCC = `#!/bin/sh
root=$(cd "$(dirname "$0")/.." && pwd)
{
  echo "Target: aarch64-none-linux-gnu"
  echo "gcc version 13.3.1"
  echo "#include <...> search starts here:"
  case " $* " in
    *" -nostdinc "*) ;;
    *)
      echo " $root/bin/../lib/gcc/aarch64-none-linux-gnu/13.3.1/include"
      echo " $root/bin/../libc/usr/include"
      ;;
  esac
  echo "End of search list."
} >&2
`

// Files with the C library of the compiler and files with -nostdinc are in one project.
func TestExternal_CrossCompiler(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the compiler is a shell script")
	}

	dir := t.TempDir()
	gcc := filepath.Join(dir, "tc", "bin", "aarch64-linux-gnu-gcc")

	writeFile(t, gcc, fakeCrossGCC)
	require.NoError(t, os.Chmod(gcc, 0o700)) //nolint:gosec // a program

	const isAarch64 = "#ifndef __aarch64__\n#error wrong target\n#endif\n"

	writeFile(t, filepath.Join(dir, "tc", "lib", "gcc", "aarch64-none-linux-gnu", "13.3.1", "include", "stddef.h"), "#error header of gcc\n")
	writeFile(t, filepath.Join(dir, "tc", "libc", "usr", "include", "string.h"), "#include <stddef.h>\nsize_t cross_len(const char *s);\n")
	writeFile(t, filepath.Join(dir, "bsd", "string.h"), "int bsd_len(const char *s);\n")
	writeFile(t, filepath.Join(dir, "app.c"), "#include <string.h>\n"+isAarch64+"size_t f(void) { return cross_len(\"a\"); }\n")
	writeFile(t, filepath.Join(dir, "kernel.c"), "#include <string.h>\n"+isAarch64+"int g(void) { return bsd_len(\"a\"); }\n")
	// Neither the headers of the compiler nor those of this machine may be found.
	writeFile(t, filepath.Join(dir, "leak.c"), "#include <stdio.h>\nint h(void) { return 0; }\n")
	writeFile(t, filepath.Join(dir, "compile_commands.json"), `[
{"directory": ".", "file": "app.c", "command": "tc/bin/aarch64-linux-gnu-gcc -c app.c"},
{"directory": ".", "file": "kernel.c", "command": "tc/bin/aarch64-linux-gnu-gcc -nostdinc -isystem bsd -c kernel.c"},
{"directory": ".", "file": "leak.c", "command": "tc/bin/aarch64-linux-gnu-gcc -nostdinc -isystem bsd -c leak.c"}]`)

	for _, linter := range []string{"clang-tidy", "include-cleaner"} {
		r := runBinary(t, dir, userEnv, "run", "--default=none", "-E", linter, "app.c", "kernel.c")
		assert.Equal(t, 0, r.code, "%s: %s%s", linter, r.stdout, r.stderr)

		r = runBinary(t, dir, userEnv, "run", "--default=none", "-E", linter, "leak.c")
		assert.Equal(t, 1, r.code, "%s: %s", linter, r.stderr)
		assert.Contains(t, r.stdout, "'stdio.h' file not found (typecheck)")
	}
}
