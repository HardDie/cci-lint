//go:build integration

package clangtidy

import (
	"fmt"
	"os/exec"
	"path"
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
	for _, c := range styleChecks(settings) {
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

// Each of the default checks has a linter or a reason to have none. This fails when a new version
// of the tool has new checks: add them to bugChecks or to withoutLinter.
func TestIntegration_NoCheckIsLost(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), tooltest.Program(t, toolName).Path,
		"--list-checks", "--checks=-*,"+strings.Join(DefaultChecks, ",")).Output()
	require.NoError(t, err)

	listed := map[string]bool{}

	for _, line := range strings.Split(string(out), "\n") {
		if name := strings.TrimSpace(line); strings.HasPrefix(line, " ") && name != "" {
			listed[name] = true
		}
	}

	require.Greater(t, len(listed), 150)

	l := &Linter{named: NamedChecks(defaults())}

	for check := range listed {
		known := l.has(check)

		for pattern := range withoutLinter {
			ok, err := path.Match(pattern, check)
			require.NoError(t, err)

			known = known || ok
		}

		assert.True(t, known, check)
	}

	// And the other way: no name in the table is misspelled.
	for _, c := range bugChecks() {
		for _, check := range c.checks() {
			assert.True(t, listed[check], "%s: %s", c.Name, check)
		}
	}
}

// All linters for bugs together find what the default checks do.
func TestIntegration_NamedFindAll(t *testing.T) {
	const source = `#include <stdlib.h>
#include <stdio.h>
#include <string.h>
int leak(void) { char *p = malloc(3); if (!p) return 1; p[0] = 1; return p[0]; }
int late(void) { char *p = malloc(3); if (!p) return 1; p[0] = 1; free(p); return p[0]; }
void twice(void) { char *p = malloc(3); free(p); free(p); }
int null(int a) { int *p = 0; if (a) return *p; return 0; }
void call(int a) { void (*f)(void) = 0; if (a) f(); }
int undefined(void) { int a; return a + 1; }
int zero(int a) { if (a == 0) return 3 / a; return 1; }
void file(void) { FILE *f = fopen("x", "r"); if (f) fgetc(f); }
int dead(int a) { int b = a; b = 3; return a; }
int size(int *p) { return sizeof(p) / sizeof(p[0]) + sizeof(sizeof(p)); }
void set(char *p) { memset(p, 5, 0); }
`

	run := func(l *Linter) []result.Issue {
		dir := t.TempDir()
		issues, err := l.Run(t.Context(), realContext(t, dir, []string{write(t, filepath.Join(dir, "a.c"), source)}))
		require.NoError(t, err)

		return issues
	}

	var want, got, names []string

	for _, i := range run(New(nil)) {
		at := strings.LastIndex(i.Text, " (")
		want = append(want, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text[:at]))
	}

	for _, c := range NamedChecks(defaults()) {
		names = append(names, c.Name)
	}

	found := byLinter(nil)

	for _, i := range run(merged(t, nil, defaults(), names...)) {
		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, i.Text))
		found[i.FromLinter]++
	}

	assert.Subset(t, got, want)

	for _, n := range []string{
		"division-by-zero", "invalid-free", "memory-leak", "null-dereference", "resource-leak", "uninitialized-value",
		"unused-value", "use-after-free",
	} {
		assert.Positive(t, found[n], n)
	}

	for _, i := range run(merged(t, &config.ClangTidySettings{}, defaults(), names...)) {
		assert.NotEqual(t, "clang-tidy", i.FromLinter, i.Text)
	}
}
