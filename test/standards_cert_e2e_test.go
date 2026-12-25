//go:build e2e && integration

package test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The labels come from clang-tidy and cppcheck: the wording and the flags of compilers differ.
func TestExternal_PresetCertC(t *testing.T) {
	dir := copyProject(t, "cert-c")

	r := runBinary(t, dir, userEnv, "run", "src/good.c")
	assert.Equal(t, 0, r.code, r.stdout+r.stderr)

	r = runBinary(t, dir, userEnv, "run", "src/bad.c")
	assert.Equal(t, 1, r.code, r.stderr)

	for _, want := range []string{
		"(bugprone-reserved-identifier,cert-dcl37-c) [CERT DCL37-C]",
		"(clang-analyzer-core.uninitialized.UndefReturn) [CERT EXP33-C]",
		"(uninitvar) [CERT EXP33-C]",
		"(clang-analyzer-security.ArrayBound) [CERT ARR30-C]",
		"(arrayIndexOutOfBounds) [CERT ARR30-C]",
		"(clang-analyzer-core.StackAddressEscape) [CERT DCL30-C]",
		"(zerodiv) [CERT INT33-C]",
		"(clang-analyzer-unix.Malloc) [CERT MEM30-C]",
		"cert-exp42-c,cert-flp37-c) [CERT EXP42-C]",
		"cert-exp45-c) [CERT EXP45-C]",
		"cert-flp30-c) [CERT FLP30-C]",
		"cert-env33-c) [CERT ENV33-C]",
		"(cert-msc30-c,misc-predictable-rand) [CERT MSC30-C]",
		"cert-err34-c) [CERT ERR34-C]",
		"(concurrency-mt-unsafe) [CERT CON33-C]",
		"[CERT INT31-C]",
	} {
		assert.Contains(t, r.stdout, want)
	}

	// The recommendations are off.
	r = runBinary(t, dir, userEnv, "run", "src/advice.c")
	assert.NotContains(t, r.stdout, "readability-")
}

func TestExternal_PresetCertCRecommendations(t *testing.T) {
	var (
		dir    = copyProject(t, "cert-c")
		config = filepath.Join(dir, ".cci-lint.yml")
		advice = []string{
			"(bugprone-macro-parentheses) [CERT PRE01-C] [CERT PRE02-C]",
			"(bugprone-chained-comparison) [CERT EXP13-C]",
			"(readability-braces-around-statements) [CERT EXP19-C]",
			"(bugprone-unhandled-code-paths) [CERT MSC01-C]",
			"(bugprone-signed-bitwise) [CERT INT13-C]",
			"(misc-use-internal-linkage) [CERT DCL15-C]",
			"(truncLongCastAssignment) [CERT INT18-C]",
		}
	)

	writeFile(t, config, "version: \"1\"\npresets: [cert-c-recommendations]\n")

	r := runBinary(t, dir, userEnv, "run", "src/advice.c", "src/bad.c")
	assert.Equal(t, 1, r.code, r.stderr)

	for _, want := range advice {
		assert.Contains(t, r.stdout, want)
	}

	// Of the rules, only what the default checks of the linters find.
	assert.NotContains(t, r.stdout, "[CERT CON33-C]")
	assert.NotContains(t, r.stdout, "cert-env33-c")

	writeFile(t, config, "version: \"1\"\npresets: [cert-c, cert-c-recommendations]\n")

	r = runBinary(t, dir, userEnv, "run", "src/advice.c", "src/bad.c")
	assert.Equal(t, 1, r.code, r.stderr)

	for _, want := range append(advice, "cert-env33-c) [CERT ENV33-C]", "[CERT CON33-C]") {
		assert.Contains(t, r.stdout, want)
	}
}
