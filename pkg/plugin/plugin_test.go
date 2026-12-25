package plugin

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/lint/linter"
)

func TestRegister(t *testing.T) {
	create := func(map[string]any) (*linter.Config, error) { return nil, nil }

	Register("test-b", create)
	Register("test-a", create)

	assert.Equal(t, []string{"test-a", "test-b"}, Names())
	assert.NotNil(t, Get("test-a"))
	assert.Nil(t, Get("nope"))
	assert.Panics(t, func() { Register("test-a", create) })
	assert.Panics(t, func() { Register("", create) })
	assert.Panics(t, func() { Register("test-c", nil) })
}

func TestDecodeSettings(t *testing.T) {
	var s struct {
		MaxLines int `mapstructure:"max-lines"`
	}

	require.NoError(t, DecodeSettings(map[string]any{"max-lines": 3}, &s))
	assert.Equal(t, 3, s.MaxLines)
	require.NoError(t, DecodeSettings(nil, &s))
	require.ErrorContains(t, DecodeSettings(map[string]any{"max": 3}, &s), "max")
}
