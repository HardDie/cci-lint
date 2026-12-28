//go:build integration

package clangtidy

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

func byLinter(issues []result.Issue) map[string]int {
	res := map[string]int{}
	for _, i := range issues {
		res[i.FromLinter]++
	}

	return res
}

// Each linter finds its problem, in the same process.
func TestIntegration_Named(t *testing.T) {
	const header = `#pragma once
#include "cycle.h"
namespace std { using size_t = decltype(sizeof(0)); }
using std::size_t;
namespace { int hidden; }
`

	const source = `#include "h.h"
#define NULL 0
// TODO fix
using namespace std;
namespace demo {
class Base {
 public:
  Base(int v) : v_(v) {}
  virtual ~Base();
  virtual void Draw(int color);
  Base *operator&();
  int Get() { return v_; }
 private:
  int v_;
};
class Derived : public Base {
 public:
  virtual void Draw(int color = 1);
};










}
long long Big(long double d, const int *p) {
  int *q = const_cast<int *>(p);
  if (d > 1) q = NULL;
  switch (*p) { case 1: return 2; }
  return (long long)d + *q;
}
extern "C" { int atoi(const char *); char *strtok(char *, const char *); void *malloc(size_t); }
#if 1
#endif
int __reserved(int *in) {
  int a, b = 1;
  malloc(1);
  strtok(nullptr, "");
  return b + *in + atoi("1");
}
`

	settings := defaults()
	settings.IdentifierNaming = map[string]config.NameStyle{"function": {Case: "lower_case"}}

	settings.UnusedResult.Functions = []string{"malloc"}

	var names []string
	for _, c := range NamedChecks(settings) {
		names = append(names, c.Name)
	}

	for name, raw := range map[string]*config.ClangTidySettings{"alone": nil, "with clang-tidy": {}} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			files := []string{
				write(t, filepath.Join(dir, "a.cc"), source),
				write(t, filepath.Join(dir, "cycle.h"), "#pragma once\n#include \"h.h\"\n"),
				write(t, filepath.Join(dir, "h.h"), header),
			}

			issues, err := merged(t, raw, settings, names...).Run(t.Context(), realContext(t, dir, files))
			require.NoError(t, err)

			got := byLinter(issues)
			for _, n := range names {
				assert.Positive(t, got[n], n)
			}

			assert.Zero(t, got["typecheck"], "%v", issues)
		})
	}
}

// The tool knows all options that are written.
func TestIntegration_NamedOptionsExist(t *testing.T) {
	settings := defaults()
	settings.IdentifierNaming = map[string]config.NameStyle{}

	for _, kind := range NameKinds {
		settings.IdentifierNaming[kind] = config.NameStyle{Case: "lower_case", Prefix: "a", Suffix: "b", Ignore: "c"}
	}

	l := &Linter{named: NamedChecks(settings)}

	path, remove, err := l.writeOptions("")
	require.NoError(t, err)
	defer remove()

	checks, err := l.checksFor("", "")
	require.NoError(t, err)

	out, err := exec.CommandContext(t.Context(), tooltest.Program(t, toolName).Path,
		"--verify-config", "--checks="+checks, "--config-file="+path).CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Contains(t, string(out), "No config errors detected")
}

// A kind without a style takes the one of a wider kind, whatever a .clang-tidy says.
func TestIntegration_NamingIgnoresTidyFile(t *testing.T) {
	const naming = "readability-identifier-naming."

	settings := defaults()
	settings.IdentifierNaming = map[string]config.NameStyle{"member": {Case: "lower_case"}, "variable": {Case: "lower_case"}}

	for name, raw := range map[string]*config.ClangTidySettings{"alone": nil, "with clang-tidy": {}} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			file := write(t, filepath.Join(dir, "a.cc"), "struct s { int Bad; };\nvoid Fine() { int Local = 0; (void)Local; }\n")
			write(t, filepath.Join(dir, configName), "Checks: '-*,readability-identifier-naming'\nCheckOptions:\n  "+
				naming+"PublicMemberPrefix: zz\n  "+naming+"LocalVariableCase: CamelCase\n  "+naming+"FunctionCase: lower_case\n")

			issues, err := merged(t, raw, settings, "identifier-naming").Run(t.Context(), realContext(t, dir, []string{file}))
			require.NoError(t, err)

			var got []string
			for _, i := range issues {
				got = append(got, i.FromLinter+" "+strings.Split(i.Text, "'")[1])
			}

			assert.Equal(t, []string{"identifier-naming Bad", "identifier-naming Local"}, got)
		})
	}
}

func TestIntegration_NamedFix(t *testing.T) {
	dir := t.TempDir()
	file := write(t, filepath.Join(dir, "a.cc"), "int *p = 0;\n")

	lc := realContext(t, dir, []string{file})
	lc.Fix = true

	issues, err := merged(t, nil, defaults(), "use-nullptr").Run(t.Context(), lc)
	require.NoError(t, err)
	require.Len(t, issues, 1)
	require.NotNil(t, issues[0].Fix)
	assert.Equal(t, "nullptr", issues[0].Fix.Edits[0].NewText)
}
