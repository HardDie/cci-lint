package lintersdb

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	schemafiles "github.com/HardDie/cci-lint/jsonschema"
	"github.com/HardDie/cci-lint/pkg/config"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/result"
	"github.com/HardDie/cci-lint/pkg/tools"
)

type fakeLinter struct{ name string }

func (f fakeLinter) Name() string { return f.name }
func (fakeLinter) Desc() string   { return "fake" }
func (fakeLinter) Run(context.Context, *linter.Context) ([]result.Issue, error) {
	return nil, nil
}

type fakeBuilder []*linter.Config

func (b fakeBuilder) Build(*config.Config) ([]*linter.Config, error) { return b, nil }

func fakeLinters() fakeBuilder {
	return fakeBuilder{
		linter.NewConfig(fakeLinter{"alpha"}).WithGroups(config.GroupStandard, config.GroupFast),
		linter.NewConfig(fakeLinter{"beta"}).WithGroups(config.GroupStandard),
		linter.NewConfig(fakeLinter{"gamma"}),
	}
}

func names(lcs []*linter.Config) []string {
	var out []string
	for _, lc := range lcs {
		out = append(out, lc.Name())
	}

	return out
}

func TestGetEnabledLinters(t *testing.T) {
	tests := []struct {
		name    string
		linters config.Linters
		want    []string
	}{
		{name: "standard", linters: config.Linters{Default: config.GroupStandard}, want: []string{"alpha", "beta"}},
		{name: "empty default is standard", linters: config.Linters{}, want: []string{"alpha", "beta"}},
		{name: "fast", linters: config.Linters{Default: config.GroupFast}, want: []string{"alpha"}},
		{name: "all", linters: config.Linters{Default: config.GroupAll}, want: []string{"alpha", "beta", "gamma"}},
		{name: "none", linters: config.Linters{Default: config.GroupNone}, want: nil},
		{
			name:    "enable and disable",
			linters: config.Linters{Default: config.GroupStandard, Enable: []string{"gamma"}, Disable: []string{"alpha"}},
			want:    []string{"beta", "gamma"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Linters: tt.linters}

			m, err := NewManager(cfg, fakeLinters())
			require.NoError(t, err)

			got, err := m.GetEnabledLinters()
			require.NoError(t, err)
			assert.Equal(t, tt.want, names(got))
		})
	}
}

func TestGetEnabledLinters_Errors(t *testing.T) {
	tests := []struct {
		name    string
		linters config.Linters
		wantErr string
	}{
		{name: "unknown group", linters: config.Linters{Default: "most"}, wantErr: "unknown value"},
		{name: "unknown enable", linters: config.Linters{Enable: []string{"nope"}}, wantErr: "linters.enable"},
		{name: "unknown disable", linters: config.Linters{Disable: []string{"nope"}}, wantErr: "linters.disable"},
		{
			name:    "both",
			linters: config.Linters{Enable: []string{"beta"}, Disable: []string{"beta"}},
			wantErr: "both enabled and disabled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewManager(&config.Config{Linters: tt.linters}, fakeLinters())
			require.NoError(t, err)

			_, err = m.GetEnabledLinters()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestNewManager_Duplicate(t *testing.T) {
	_, err := NewManager(&config.Config{}, fakeLinters(), fakeLinters())
	require.ErrorContains(t, err, "registered twice")
}

func TestGetLinterConfig(t *testing.T) {
	m, err := NewManager(&config.Config{}, fakeLinters())
	require.NoError(t, err)

	assert.Equal(t, "beta", m.GetLinterConfig("beta").Name())
	assert.Nil(t, m.GetLinterConfig("nope"))
}

// Built-in entries must be alphabetical (nolintlint, once added, is last).
func TestBuiltinLintersAreSorted(t *testing.T) {
	lcs, err := NewLinterBuilder().Build(config.NewDefault())
	require.NoError(t, err)
	require.NotEmpty(t, lcs)

	got := names(lcs)
	if got[len(got)-1] == "nolintlint" {
		got = got[:len(got)-1]
	}

	assert.True(t, slices.IsSorted(got), "builder_linter.go entries are not sorted: %v", got)
}

// Every built-in linter needs metadata, must be known to the JSON Schema and may only use known tools.
func TestBuiltinLintersMatchSchema(t *testing.T) {
	lcs, err := NewLinterBuilder().Build(config.NewDefault())
	require.NoError(t, err)

	var doc struct {
		Defs struct {
			LinterName struct {
				Enum []string `json:"enum"`
			} `json:"linterName"`
		} `json:"$defs"`
	}
	require.NoError(t, json.Unmarshal(schemafiles.Schema, &doc))

	manifest, err := tools.LoadManifest()
	require.NoError(t, err)

	for _, lc := range lcs {
		for _, name := range lc.Tools {
			assert.Contains(t, manifest.Tools, name, lc.Name())
		}

		assert.NotEmpty(t, lc.Since, lc.Name())
		assert.NotEmpty(t, lc.URL, lc.Name())
		assert.NotEmpty(t, lc.Linter.Desc(), lc.Name())
	}

	assert.ElementsMatch(t, names(lcs), doc.Defs.LinterName.Enum,
		"update $defs.linterName in jsonschema/cci-lint.jsonschema.json")
}

func TestBuild_NilConfig(t *testing.T) {
	lcs, err := NewLinterBuilder().Build(nil)
	require.NoError(t, err)
	assert.Empty(t, lcs)
}
