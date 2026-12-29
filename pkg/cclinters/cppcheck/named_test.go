package cppcheck

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
)

func defaults() *config.LintersSettings { return &config.NewDefault().Linters.Settings }

// merged returns the linter that "run" makes of the cppcheck linter, if raw is not nil, and the named ones.
func merged(t *testing.T, raw *config.CppcheckSettings, settings *config.LintersSettings, names ...string) *Linter {
	t.Helper()

	var lcs []*linter.Config

	for _, c := range NamedChecks(settings) {
		if slices.Contains(names, c.Name) {
			lcs = append(lcs, linter.NewConfig(NewNamed(c)))
		}
	}

	if raw != nil { // in the middle, as in the registry
		lcs = slices.Insert(lcs, len(lcs)/2, linter.NewConfig(New(raw)))
	}

	lcs = Merge(lcs)
	require.Len(t, lcs, 1)

	l := lcs[0].Linter.(*Linter)
	require.Len(t, l.named, len(names))

	return l
}

func byID(issues []result.Issue) map[string]string {
	res := map[string]string{}

	for _, i := range issues {
		if len(i.Checks) > 0 {
			res[strings.TrimPrefix(i.Checks[0], "cppcheck:")] = i.FromLinter
		} else {
			res[i.Text] = i.FromLinter
		}
	}

	return res
}

func TestNamedChecks(t *testing.T) {
	var names, ids []string

	for _, c := range NamedChecks(defaults()) {
		names, ids = append(names, c.Name), append(ids, c.IDs...)

		l := NewNamed(c)
		assert.Equal(t, c.Name, l.Name())
		assert.Equal(t, c.Doc, l.Desc())
		assert.Subset(t, c.IDs, c.off)

		for _, id := range c.IDs { // also not by a glob of another one
			for _, other := range NamedChecks(defaults()) {
				assert.Equal(t, other.Name == c.Name, other.has(id), "%s: %s", other.Name, id)
			}

			for pattern := range withoutLinter {
				assert.False(t, matchesID(pattern, id), "%s: %s", pattern, id)
			}
		}
	}

	assert.True(t, slices.IsSorted(names))
	slices.Sort(ids)
	assert.Equal(t, slices.Compact(slices.Clone(ids)), ids, "a message belongs to one linter")
}

func TestMerge(t *testing.T) {
	other := linter.NewConfig(nil)
	assert.Equal(t, []*linter.Config{other}, Merge([]*linter.Config{other}))

	l := merged(t, &config.CppcheckSettings{Enable: []string{"warning"}, Suppress: []string{"x"}}, defaults(),
		"shadowed-names", "variable-scope")
	assert.Equal(t, "cppcheck", l.Name())
	assert.Equal(t, []string{"--xml", "--quiet", "--enable=warning,style", "--suppress=x"}, l.commonArgs(l.groups()))
	assert.Equal(t, "cppcheck", merged(t, nil, defaults(), "shadowed-names", "variable-scope").Name())
}

func TestRun_Named(t *testing.T) {
	const (
		bounds = "Array 'a[2]' accessed at index 5, which is out of bounds. (arrayIndexOutOfBounds)"
		init   = "Redundant initialization for 'd'. The initialized value is overwritten before it is read. (redundantInitialization)"
		label  = "Label 'x' is not used. (unusedLabel)"
		shadow = "Local variable 'c' shadows outer variable (shadowVariable)"
	)

	for name, tt := range map[string]struct {
		raw   *config.CppcheckSettings
		names []string
		set   func(s *config.LintersSettings)
		want  map[string]string
		log   string
	}{
		"alone": {
			names: []string{"shadowed-names"},
			want:  map[string]string{"shadowVariable": "shadowed-names"},
		},
		"the style of others is not shown by cppcheck": {
			raw: &config.CppcheckSettings{}, names: []string{"shadowed-names"},
			want: map[string]string{"shadowVariable": "shadowed-names", bounds: "cppcheck"},
		},
		"cppcheck with style": {
			raw: &config.CppcheckSettings{Enable: []string{"style"}, Inconclusive: true}, names: []string{"shadowed-names"},
			want: map[string]string{
				"shadowVariable": "shadowed-names", bounds: "cppcheck", label: "cppcheck", init: "cppcheck",
				"Parameter 'p' can be declared as pointer to const (constParameterPointer)": "cppcheck",
			},
		},
		"a message that is off comes from nobody": {
			raw: &config.CppcheckSettings{Enable: []string{"style"}, Inconclusive: true}, names: []string{"const-parameter", "unused-value"},
			want: map[string]string{
				"constParameterPointer": "const-parameter", shadow: "cppcheck", bounds: "cppcheck", label: "cppcheck",
			},
		},
		"settings": {
			names: []string{"unused-value"},
			set:   func(s *config.LintersSettings) { s.UnusedValue.Initializers = true },
			want:  map[string]string{"redundantInitialization": "unused-value"},
		},
		"suppress is for cppcheck only": {
			raw:   &config.CppcheckSettings{Enable: []string{"style"}, Suppress: []string{"shadowVariable", "*a*"}},
			names: []string{"shadowed-names"},
			want: map[string]string{
				"shadowVariable": "shadowed-names",
			},
			log: "suppress shadowVariable has no effect, because the linter shadowed-names is enabled",
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t, map[string]string{"a.c": ""}, cc("a.c"))
			p.answer(t, always("style.xml"))

			settings := defaults()
			if tt.set != nil {
				tt.set(settings)
			}

			issues, err := merged(t, tt.raw, settings, tt.names...).Run(t.Context(), p.lc)
			require.NoError(t, err)
			assert.Equal(t, tt.want, byID(issues))
			require.Len(t, p.calls, 1, "one process for all")
			assert.NotContains(t, p.calls[0], "--suppress=shadowVariable")

			if tt.log == "" {
				assert.NotContains(t, p.log.String(), "WARN")
			} else {
				assert.Contains(t, p.log.String(), tt.log)
			}
		})
	}
}

func TestRun_NamedText(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": ""})
	p.answer(t, always("style.xml"))

	want := p.issue("a.c", 3, 9, "warning", "Local variable 'c' shadows outer variable")
	want.FromLinter, want.Checks = "shadowed-names", []string{"cppcheck:shadowVariable"}

	issues, err := merged(t, nil, defaults(), "shadowed-names").Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Equal(t, []result.Issue{want}, issues)
}

// Without the cppcheck linter a file that it can't read is a warning, not an issue.
func TestRun_NamedCritical(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": ""})
	p.answer(t, always("syntax.xml"))

	issues, err := merged(t, nil, defaults(), "shadowed-names").Run(t.Context(), p.lc)
	require.NoError(t, err)
	assert.Empty(t, issues)
	assert.Contains(t, p.log.String(), "cppcheck gave up on 1 of 1 files")
}

// The check of all files is the only one that unused-function needs.
func TestRun_NamedUnused(t *testing.T) {
	p := newProject(t, map[string]string{"a.c": ""}, cc("a.c"))
	p.answer(t, always("unused.xml"))

	issues, err := merged(t, nil, defaults(), "unused-function").Run(t.Context(), p.lc)
	require.NoError(t, err)
	require.NotEmpty(t, issues)
	assert.Equal(t, "unused-function", issues[0].FromLinter)
	assert.NotContains(t, issues[0].Text, "(unusedFunction)")
	require.Len(t, p.calls, 1)
	assert.True(t, isUnusedCall(p.calls[0]))
}

// A message that is in no list is always shown.
func TestRun_NoRule(t *testing.T) {
	for _, raw := range []*config.CppcheckSettings{nil, {}} {
		p := newProject(t, map[string]string{"a.c": ""})
		p.answer(t, always("unknown.xml"))

		issues, err := merged(t, raw, defaults(), "shadowed-names").Run(t.Context(), p.lc)
		require.NoError(t, err)
		require.Len(t, issues, 1)
		assert.True(t, issues[0].NoRule)
		assert.Equal(t, "cppcheck", issues[0].FromLinter)
		assert.Equal(t, "Something new. (brandNew)", issues[0].Text)
	}
}

// cppcheck --errorlist does not have these: they are put together from parts, or need a certain
// library. They were found in its source and in real projects.
func TestIsKnown_NotInErrorList(t *testing.T) {
	for _, id := range []string{
		"allocaCalled", "copyCtorNoAllocation", "ctuArrayIndex", "ctuPointerArith", "ctunullpointer",
		"ctunullpointerOutOfMemory", "ctuuninitvar", "derefInvalidIteratorRedundantCheck", "floatConversionOverflowCond",
		"ftellTextModeFile", "getsCalled", "integerOverflowCond", "iterateByValue", "nullPointerArithmeticOutOfMemory",
		"nullPointerArithmeticOutOfResources", "passedByValueCallback", "returnImplicitInt", "safeIntegerOverflow", "safeSignConversion", "shiftTooManyBitsCond",
		"shiftTooManyBitsSignedCond", "signConversionCond", "tooLargeBitField", "uninitDerivedMemberVarNoCtor",
		"uninitDerivedMemberVarPrivateNoCtor", "uninitMemberVarNoCtor", "uninitMemberVarPrivateNoCtor",
	} {
		assert.True(t, isKnown(id), id)
	}

	assert.False(t, isKnown("brandNew"))
}
