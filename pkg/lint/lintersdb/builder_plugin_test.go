package lintersdb

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/plugin"
)

func init() {
	plugin.Register("test-good", func(settings map[string]any) (*linter.Config, error) {
		if settings["fail"] == true {
			return nil, errors.New("bad settings")
		}

		return linter.NewConfig(fakeLinter{"test-good"}).WithURL("https://example.com/own"), nil
	})
	plugin.Register("test-name", func(map[string]any) (*linter.Config, error) {
		return linter.NewConfig(fakeLinter{"other"}), nil
	})
	plugin.Register("test-nil", func(map[string]any) (*linter.Config, error) { return nil, nil })
}

func buildCustom(name string, custom config.CustomLinter) ([]*linter.Config, error) {
	cfg := config.NewDefault()
	cfg.Linters.Custom = map[string]config.CustomLinter{name: custom}

	return NewPluginBuilder().Build(cfg)
}

func TestPluginBuilder(t *testing.T) {
	lcs, err := buildCustom("test-good", config.CustomLinter{Type: config.CustomModule})
	require.NoError(t, err)
	require.Len(t, lcs, 1)
	assert.Equal(t, "https://example.com/own", lcs[0].URL)
	assert.Empty(t, lcs[0].Groups)

	lcs, err = buildCustom("proc", config.CustomLinter{
		Type: config.CustomProcess, Path: "x", CompilerFlags: true, Description: "Checks.", OriginalURL: "https://example.com",
	})
	require.NoError(t, err)
	require.Len(t, lcs, 1)
	assert.Equal(t, "proc", lcs[0].Name())
	assert.Equal(t, "Checks.", lcs[0].Linter.Desc())
	assert.Equal(t, "https://example.com", lcs[0].URL)
	assert.True(t, lcs[0].UsesFlags)

	lcs, err = NewPluginBuilder().Build(nil)
	require.NoError(t, err)
	assert.Empty(t, lcs)
}

func TestPluginBuilder_Errors(t *testing.T) {
	module := config.CustomLinter{Type: config.CustomModule}

	for name, want := range map[string]string{
		"nope": "cci-lint custom", "test-name": `the name "other"`, "test-nil": "returned no linter",
	} {
		_, err := buildCustom(name, module)
		require.ErrorContains(t, err, want)
		require.ErrorContains(t, err, "linters.custom."+name)
	}

	module.Settings = map[string]any{"fail": true}
	_, err := buildCustom("test-good", module)
	require.ErrorContains(t, err, "bad settings")
}
