package standards

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/result"
)

func loadPresets(t *testing.T, names ...string) *config.Config {
	t.Helper()

	path := filepath.Join(t.TempDir(), ".cci-lint.yml")
	content := "version: \"1\"\npresets: [" + strings.Join(names, ", ") + "]\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	cfg := config.NewDefault()
	require.NoError(t, config.LoadFile(path, cfg))

	return cfg
}

// certChecks returns the checks of linter in the map, for the rules of a category.
func certChecks(s *Standard, category, linter string) []string {
	var res []string

	for _, r := range s.Rules {
		if r.Category != category {
			continue
		}

		for _, spec := range r.Checks {
			if check, ok := strings.CutPrefix(spec, linter+":"); ok && !slices.Contains(res, check) {
				res = append(res, check)
			}
		}
	}

	return res
}

// The map and the presets must name the same checks of clang-tidy.
func TestCERT_Presets(t *testing.T) {
	s, err := Load("cert-c")
	require.NoError(t, err)

	for preset, category := range map[string]string{
		"cert-c":                 "rule",
		"cert-c-recommendations": "recommendation",
	} {
		var (
			cfg     = loadPresets(t, preset)
			enabled = cfg.Linters.Settings.ClangTidy.Checks
			mapped  = certChecks(s, category, "clang-tidy")
		)

		require.NotEmpty(t, mapped)

		for _, check := range mapped {
			assert.True(t, slices.ContainsFunc(enabled, func(p string) bool { return glob(p, check) }),
				"%s does not enable %s", preset, check)
		}

		for _, check := range enabled {
			assert.True(t, slices.ContainsFunc(mapped, func(p string) bool { return glob(p, check) }),
				"%s enables %s, which is in no %s", preset, check, category)
		}

		for _, r := range s.Rules {
			if r.Category != category {
				continue
			}

			for _, spec := range r.Checks {
				if name, _, _ := strings.Cut(spec, ":"); name != "typecheck" {
					assert.Contains(t, cfg.Linters.Enable, name, r.ID)
				}
			}
		}

		assert.False(t, cfg.Issues.UniqByLine)
		assert.Zero(t, cfg.Issues.MaxSame)
		assert.Zero(t, cfg.Issues.MaxPerLinter)
	}
}

func TestCERT_BothPresets(t *testing.T) {
	for _, names := range [][]string{{"cert-c", "cert-c-recommendations"}, {"cert-c-recommendations", "cert-c"}} {
		cfg := loadPresets(t, names...).Linters

		assert.Contains(t, cfg.Enable, "macro-style")
		assert.Contains(t, cfg.Settings.Cppcheck.Enable, "style")

		for _, check := range []string{"cert-env33-c", "readability-isolate-declaration"} {
			assert.Contains(t, cfg.Settings.ClangTidy.Checks, check)
		}

		for _, flag := range []string{"-Wconversion", "-Wshadow"} {
			assert.Contains(t, cfg.Settings.CompilerWarnings.Flags, flag)
		}

		assert.Contains(t, cfg.Settings.ClangTidy.CheckOptions, "cert-msc33-c.CustomFunctions")
		assert.Contains(t, cfg.Settings.ClangTidy.CheckOptions, "bugprone-unhandled-code-paths.WarnOnMissingElse")
	}
}

func TestCERT_Map(t *testing.T) {
	s, err := Load("cert-c")
	require.NoError(t, err)

	count := map[string]int{}

	for _, r := range s.Rules {
		count[r.Category]++

		assert.Regexp(t, `^[A-Z]{3}\d\d-C$`, r.ID)
	}

	assert.Equal(t, map[string]int{"rule": 122, "recommendation": 183}, count)

	for text, want := range map[string][]string{
		"calling 'system' uses a command processor (bugprone-command-processor,cert-env33-c)": {"ENV33-C"},
		"variable 'x' is uninitialized (clang-analyzer-core.uninitialized.UndefReturn)":       {"EXP33-C"},
	} {
		var ids []string
		for _, r := range s.RulesFor(&result.Issue{FromLinter: "clang-tidy", Text: text}) {
			ids = append(ids, r.ID)
		}

		assert.Equal(t, want, ids, text)
	}
}
