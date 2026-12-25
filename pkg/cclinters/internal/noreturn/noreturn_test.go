package noreturn

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/ccsyntax"
)

func TestFunctions(t *testing.T) {
	src := []byte("_Noreturn void fail(int code);\n__attribute__((noreturn)) void *stop(void) { }\nvoid go_on(void);\n")

	tree, err := ccsyntax.Parse(ccsyntax.C, src)
	require.NoError(t, err)

	defer tree.Close()

	f := New(&ccanalysis.Pass{Src: src, Tree: tree, Lang: ccsyntax.C}, []string{"die"})

	for _, name := range []string{"exit", "std::terminate", "::abort", "fail", "stop", "die", "app::die", "log.die", "log->die"} {
		assert.True(t, f.Has(name), name)
	}

	for _, name := range []string{"", "go_on", "app::exit", "died", "code"} {
		assert.False(t, f.Has(name), name)
	}
}
