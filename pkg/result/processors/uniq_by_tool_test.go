package processors

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func TestUniqByTool(t *testing.T) {
	issue := func(linter, text string, line int, severity, check string) result.Issue {
		i := result.Issue{FromLinter: linter, Text: text, Severity: severity, Pos: result.Position{Filename: "a.c", Line: line}}
		if check != "" {
			i.Checks = []string{check}
		}

		return i
	}

	got, err := NewUniqByTool().Process([]result.Issue{
		issue("null-dereference", "c1", 1, "error", "cppcheck:nullPointer"),
		issue("null-dereference", "t1", 1, "warning", "clang-tidy:x"),
		issue("null-dereference", "t2", 1, "warning", "clang-tidy:y"),
		issue("memory-leak", "other rule", 1, "", "cppcheck:memleak"),
		issue("null-dereference", "only cppcheck", 2, "", "cppcheck:nullPointer"),
		issue("yoda", "native 1", 3, "", ""),
		issue("yoda", "native 2", 3, "", ""),
	})
	require.NoError(t, err)

	texts := make([]string, len(got))
	for i := range got {
		texts[i] = got[i].Text
	}

	assert.Equal(t, []string{"t1", "t2", "other rule", "only cppcheck", "native 1", "native 2"}, texts)
	assert.Equal(t, []string{"clang-tidy:x", "cppcheck:nullPointer"}, got[0].Checks, "the standards need both")
	assert.Equal(t, "error", got[0].Severity)
}

func TestUniqByLine_NoRule(t *testing.T) {
	issues := []result.Issue{{Text: "a"}, {Text: "b", NoRule: true}, {Text: "c"}}

	got, err := NewUniqByLine().Process(issues)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.True(t, got[1].NoRule)
}
