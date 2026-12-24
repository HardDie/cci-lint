package ccsyntax

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLanguages(t *testing.T) {
	base := t.TempDir()
	l := Languages{
		Base:   base,
		Header: C,
		Rules: []HeaderRule{
			{Pattern: regexp.MustCompile(`^neo/c/`), Lang: C},
			{Pattern: regexp.MustCompile(`^neo/`), Lang: CPP},
		},
	}

	for name, want := range map[string]Language{
		"a.h":       C,
		"neo/a.h":   CPP,
		"neo/A.H":   CPP,
		"neo/c/a.h": C,
		"neo/a.c":   C,
		"a.hpp":     CPP,
	} {
		got, ok := l.ForPath(filepath.Join(base, filepath.FromSlash(name)))
		assert.True(t, ok, name)
		assert.Equal(t, want, got, name)
	}

	_, ok := l.ForPath(filepath.Join(base, "neo", "a.txt"))
	assert.False(t, ok)

	got, ok := Languages{}.ForPath("a.h")
	assert.True(t, ok)
	assert.Equal(t, C, got)

	got, _ = Languages{Header: CPP}.ForPath("a.h")
	assert.Equal(t, CPP, got)
}
