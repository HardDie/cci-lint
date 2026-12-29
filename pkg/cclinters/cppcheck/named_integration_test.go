//go:build integration

package cppcheck

import (
	"encoding/xml"
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/toolrun"
	"github.com/HardDie/cci-lint/pkg/tools"
	"github.com/HardDie/cci-lint/pkg/tools/tooltest"
)

// source has the problems of the linters for style, and some bugs.
const source = `#include <stdio.h>
#include <stdlib.h>
#include <string.h>
struct item { int used; int never; };
int count;
int sum(int one, int two) { return one + two; }
int read_only(int *p, struct item *it) { return *p + it->used; }
int bugs(int n)
{
    int a[2];
    char *s = malloc(10);
    int unused;
    if (n == 1) return 0;
    a[5] = 1;
    printf("%s", n);
    if (n & 0xf0 == 1) free(s);
    return a[0] / 0;
}
int cond(int i, int *v)
{
    if (v[i] && i < 10) return 1;
    long big = i * i;
label:
    return big > 3;
}
int main(void)
{
    int count = 1;
    int inner = 0;
    int dead = 5;
    int r = sum(1, 2);
    const char *text = "x";
    char *found = strchr("abc", 'b');
    unsigned u = (unsigned)r;
    if (r > 1) {
        inner = r * 2;
        r = sum(inner, inner);
    }
    if (u < 0) return 1;
    if (r == r) return 2;
    dead = r;
    return r + count ? *text : *found;
    r = 3;
}
`

func names() []string {
	var res []string
	for _, c := range NamedChecks(defaults()) {
		res = append(res, c.Name)
	}

	return res
}

func runSource(t *testing.T, l *Linter) []result.Issue {
	t.Helper()

	p := newProject(t, map[string]string{"a.c": source}, cc("a.c"))
	p.lc.Tools = map[string]tools.Program{"cppcheck": tooltest.Program(t, "cppcheck")}
	p.lc.Pool = toolrun.NewPool(0)

	issues, err := l.Run(t.Context(), p.lc)
	require.NoError(t, err)

	return issues
}

// All named linters together find what cppcheck does with all groups. Nothing gets lost.
func TestIntegration_NamedFindAll(t *testing.T) {
	var want, got []string

	for _, i := range runSource(t, New(&config.CppcheckSettings{Enable: []string{"style", unusedFunction}})) {
		id := i.Text[strings.LastIndex(i.Text, "(")+1 : len(i.Text)-1]
		want = append(want, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, id))
	}

	settings := defaults()
	settings.ConstParameter.Callbacks, settings.UnusedValue.Initializers = true, true

	found := map[string]bool{}

	for _, i := range runSource(t, merged(t, nil, settings, names()...)) {
		require.Len(t, i.Checks, 1, i.Text)
		got = append(got, fmt.Sprintf("%d:%d %s", i.Pos.Line, i.Pos.Column, strings.TrimPrefix(i.Checks[0], "cppcheck:")))
		found[i.FromLinter] = true
	}

	assert.ElementsMatch(t, want, got)

	for _, n := range []string{
		"const-parameter", "const-variable", "constant-condition", "format-string", "memory-leak", "out-of-bounds",
		"repeated-expressions", "shadowed-names", "ternary-parentheses", "unreachable-code", "unused-function",
		"unused-label", "unused-member", "unused-value", "unused-variable", "variable-scope", "division-by-zero",
	} {
		assert.True(t, found[n], n)
	}

	for _, i := range runSource(t, merged(t, &config.CppcheckSettings{Enable: []string{"style"}}, settings, names()...)) {
		assert.NotEqual(t, "cppcheck", i.FromLinter, i.Text)
	}
}

// Each message of cppcheck has a linter or a reason to have none. This fails when a new version
// of the tool has new messages: add them to NamedChecks or to withoutLinter.
func TestIntegration_NoMessageIsLost(t *testing.T) {
	out, err := exec.CommandContext(t.Context(), tooltest.Program(t, "cppcheck").Path, "--errorlist").Output()
	require.NoError(t, err)

	var list struct {
		Errors []finding `xml:"errors>error"`
	}

	require.NoError(t, xml.Unmarshal(out, &list))
	require.Greater(t, len(list.Errors), 300)

	for _, f := range list.Errors {
		assert.True(t, isKnown(f.ID), "%s: %s", f.ID, f.Msg)
	}
}
