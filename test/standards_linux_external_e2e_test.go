//go:build e2e && integration

package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExternal_PresetLinux(t *testing.T) {
	dir := copyProject(t, "linux-kernel")

	r := runBinary(t, dir, userEnv, "run", "drivers/kernel.h", "drivers/ring.h", "drivers/ring.c")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = runBinary(t, dir, userEnv, "fmt", "--diff", "drivers/kernel.h")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	writeFile(t, filepath.Join(dir, "drivers", "names.c"), `#define MaxUsers 5
#define max_users(x) (x)
#define __MAX_USERS 5
struct RingUser { int nCount; int __refs; };
union RingValue { int a; };
enum RingMode { RingFast, ring_slow, RING_OFF };
typedef unsigned long ringFlags;
static int GlobalCount;
int RingGet(int iOrder);

int RingGet(int iOrder)
{
	int szName = iOrder;
	return szName + GlobalCount;
}
`)
	writeFile(t, filepath.Join(dir, "drivers", "format.c"), `int get(int* value) {
    if(*value)
	{
	  return sizeof( int );
	}
	switch (*value) {
		case 1: return 2;
	}
	return 0;
}
`)

	r = runBinary(t, dir, userEnv, "run", "--max-issues-per-linter=0", "--max-same-issues=0", "--uniq-by-line=false", "drivers/names.c")
	assert.Equal(t, 1, r.code, r.stderr)

	for _, want := range []string{
		"macro definition 'MaxUsers'", "struct 'RingUser'", "member 'nCount'", "union 'RingValue'",
		"enum 'RingMode'", "enum constant 'RingFast'", "typedef 'ringFlags'", "variable 'GlobalCount'",
		"function 'RingGet'", "parameter 'iOrder'", "variable 'szName'",
	} {
		assert.Contains(t, r.stdout, "invalid case style for "+want)
	}

	for _, fine := range []string{"'max_users'", "'__MAX_USERS'", "'__refs'", "'ring_slow'", "'RING_OFF'"} {
		assert.NotContains(t, r.stdout, fine)
	}

	assert.Contains(t, r.stdout, "(readability-identifier-naming) [Linux 4a] (clang-tidy)")
	assert.NotContains(t, r.stdout, "[Linux 12a]")

	r = runBinary(t, dir, userEnv, "run", "drivers/format.c")
	assert.Equal(t, 1, r.code, r.stderr)
	assert.Contains(t, r.stdout, "File is not properly formatted [Linux 9] (clang-format)")

	r = runBinary(t, dir, userEnv, "fmt", "drivers/format.c")
	assert.Equal(t, 0, r.code, r.stderr)

	got, err := os.ReadFile(filepath.Join(dir, "drivers", "format.c"))
	require.NoError(t, err)
	assert.Equal(t, `int get(int *value)
{
	if (*value) {
		return sizeof(int);
	}
	switch (*value) {
	case 1:
		return 2;
	}
	return 0;
}
`, normalize(string(got)))
}
