package standards

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

// The preset turns on every linter of the map, and all rules that the addon knows are in the map.
func TestMisra(t *testing.T) {
	s, err := Load("misra-c-2012")
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), ".cci-lint.yml")
	require.NoError(t, os.WriteFile(path, []byte("version: \"1\"\npresets: [misra-c-2012]\n"), 0o600))

	cfg := config.NewDefault()
	require.NoError(t, config.LoadFile(path, cfg))
	assert.Equal(t, []string{"misra-c-2012"}, s.Presets)
	assert.Contains(t, config.Presets, "misra-c-2012")

	assert.True(t, cfg.Linters.Settings.Cppcheck.Misra.Enable)
	assert.Contains(t, cfg.Linters.Settings.Cppcheck.Enable, "style")
	assert.Equal(t, []string{"-Wall", "-Wextra", "-pedantic"}, cfg.Linters.Settings.CompilerWarnings.Flags)
	assert.Equal(t, "c99", cfg.Run.Fallback.CStd)
	assert.False(t, cfg.Issues.UniqByLine)
	assert.Zero(t, cfg.Issues.MaxSame)
	assert.Zero(t, cfg.Issues.MaxPerLinter)

	// The number of rules in each section, and of the directives.
	want := map[string]int{
		"Dir": 17, "1": 4, "2": 7, "3": 2, "4": 2, "5": 9, "6": 2, "7": 4, "8": 14, "9": 5, "10": 8, "11": 9, "12": 5,
		"13": 6, "14": 4, "15": 7, "16": 7, "17": 8, "18": 8, "19": 2, "20": 14, "21": 21, "22": 10,
	}
	got := map[string]int{}

	for _, r := range s.Rules {
		section, _, _ := strings.Cut(strings.Replace(r.ID, "Dir ", "Dir.", 1), ".")
		got[section]++

		if section != "Dir" {
			assert.True(t, strings.HasSuffix(r.ID, "."+strconv.Itoa(got[section])), "%s is in its place", r.ID)
		}

		assert.Contains(t, []string{"mandatory", "required", "advisory"}, r.Category)

		words := len(strings.Fields(r.Title))
		assert.True(t, words >= 3 && words <= 10, r.Title)

		for _, c := range r.Checks {
			linter, check, _ := strings.Cut(c, ":")
			assert.True(t, linter == "typecheck" || slices.Contains(cfg.Linters.Enable, linter), c)

			if rule, ok := strings.CutPrefix(check, "misra-c2012-"); ok && section != "Dir" {
				assert.Equal(t, r.ID, rule)
			}
		}
	}

	assert.Equal(t, want, got)

	rules := s.RulesFor(&result.Issue{FromLinter: "cppcheck", Text: "MISRA rule 10.4 (misra-c2012-10.4)"})
	require.Len(t, rules, 1)
	assert.Equal(t, "MISRA C:2012 10.4", rules[0].Label)
}
