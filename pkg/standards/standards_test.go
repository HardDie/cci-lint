package standards

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/result"
)

func TestLoad(t *testing.T) {
	require.Equal(t, []string{"cert-c", "linux-kernel", "misra-c-2012"}, Names())

	for _, name := range Names() {
		s, err := Load(name)
		require.NoError(t, err)
		assert.NotEmpty(t, s.Presets)
	}

	_, err := Load("nope")
	require.EqualError(t, err, `unknown standard "nope", want one of cert-c, linux-kernel, misra-c-2012`)
}

func TestForPresets(t *testing.T) {
	got, err := ForPresets([]string{"idtech", "cert-c"})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "cert-c", got[0].Name)

	got, err = ForPresets(nil)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestValidate(t *testing.T) {
	rule := Rule{ID: "1", Title: "t", Category: "c", Coverage: None}

	for want, change := range map[string]func(s *Standard){
		"":                 func(*Standard) {},
		"the name is":      func(s *Standard) { s.Name = "b" },
		"title, label":     func(s *Standard) { s.Label = "" },
		"must be unique":   func(s *Standard) { s.Rules = append(s.Rules, rule) },
		"needs checks":     func(s *Standard) { s.Rules[0].Coverage = Full },
		"has checks":       func(s *Standard) { s.Rules[0].Checks = []string{"x"} },
		"is not in checks": func(s *Standard) { s.Rules[0].Unlabelled = []string{"x"} },
		"unknown coverage": func(s *Standard) { s.Rules[0].Coverage = "some" },
	} {
		s := &Standard{Name: "a", Title: "a", Label: "a", URL: "a", Organization: "a", Rules: []Rule{rule}}
		change(s)

		if err := s.validate("a"); want == "" {
			require.NoError(t, err)
		} else {
			require.ErrorContains(t, err, want)
		}
	}
}

// A named linter for a check of a tool keeps the rules of the check.
func TestRulesFor_NamedLinter(t *testing.T) {
	s := &Standard{Name: "x", Label: "X", Rules: []Rule{
		{ID: "1", Checks: []string{"clang-tidy:cert-err34-c"}}, {ID: "2", Checks: []string{"clang-tidy"}},
	}}

	assert.Equal(t, []result.Rule{{Standard: "x", ID: "1", Label: "X 1"}, {Standard: "x", ID: "2", Label: "X 2"}},
		s.RulesFor(&result.Issue{FromLinter: "unchecked-conversion", Checks: []string{"clang-tidy:cert-err34-c"}}))
	assert.Empty(t, s.RulesFor(&result.Issue{FromLinter: "shadowed-names", Checks: []string{"cppcheck:cert-err34-c"}}))
	assert.Empty(t, s.RulesFor(&result.Issue{FromLinter: "yoda"}))
}

func TestRulesFor(t *testing.T) {
	s := &Standard{Name: "std", Label: "STD", Rules: []Rule{
		{ID: "1", Checks: []string{"clang-tidy:cert-*", "cppcheck:uninitvar"}},
		{ID: "2", Checks: []string{"line-length"}},
		{ID: "3", Checks: []string{"clang-tidy:bugprone-*-use"}},
		{ID: "4"},
		{ID: "5", Checks: []string{"line-length", "clang-format"}, Unlabelled: []string{"line-length"}},
	}}

	for text, tt := range map[string]struct {
		linter string
		want   []string
	}{
		"use f() (bugprone-x-use,cert-err33-c)": {"clang-tidy", []string{"1", "3"}},
		"x (uninitvar)":                         {"cppcheck", []string{"1"}},
		"y (uninitvar)":                         {"clang-tidy", nil},
		"line is long":                          {"line-length", []string{"2"}},
		"not formatted":                         {"clang-format", []string{"5"}},
		"no check in f(cert-x) here":            {"clang-tidy", nil},
		"z (cert-x)":                            {"typecheck", nil},
	} {
		var ids []string

		for _, r := range s.RulesFor(&result.Issue{FromLinter: tt.linter, Text: text}) {
			ids = append(ids, r.ID)
			assert.Equal(t, "std", r.Standard)
			assert.Equal(t, "STD "+r.ID, r.Label)
		}

		assert.Equal(t, tt.want, ids, text)
	}
}
