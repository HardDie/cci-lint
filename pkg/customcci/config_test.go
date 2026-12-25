package customcci

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()

	_, err := Load(dir)
	require.ErrorIs(t, err, ErrNoConfig)

	json := `{"version": "v0.2.0", "plugins": [{"module": "example.com/a", "path": "a"}]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".custom-cci.json"), []byte(json), 0o600))

	cfg, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, &Config{
		Version: "v0.2.0", Name: "custom-cci", Destination: ".",
		Plugins: []Plugin{{Module: "example.com/a", Path: "a"}},
	}, cfg)
	require.NoError(t, cfg.validate())

	require.NoError(t, os.WriteFile(filepath.Join(dir, ".custom-cci.yml"), []byte("version: v0.2.0\nplugin: []\n"), 0o600))

	_, err = Load(dir)
	require.ErrorContains(t, err, `line 2: unknown key "plugin"`)
}

func TestValidate(t *testing.T) {
	const plugins = "\nplugins: [{module: example.com/a, version: v1.0.0}]"

	tests := []struct{ yaml, want string }{
		{"", "plugins: at least one"},
		{"version: v0.2.0", "plugins: at least one"},
		{"name: x" + plugins, "version: is required"},
		{"version: v0.2.0\npath: x" + plugins, "can't be used together"},
		{"version: 0.2" + plugins, "not a full version"},
		{"version: latest" + plugins, "not a full version"},
		{"version: \"v0.2.0\\n\"" + plugins, "not a full version"},
		{"version: v0.1.0" + plugins, "use v0.2.0 or later"},
		{"version: v0.2.0\nname: a/b" + plugins, "name:"},
		{"version: v0.2.0\nname: ..", "name:"},
		{"version: v0.2.0\nname: \"\"", "name:"},
		{"version: v0.2.0\ndestination: \"\"" + plugins, "destination:"},
		{"version: v0.2.0\nplugins: [{version: v1.0.0}]", "plugins[0]: module: is required"},
		{"version: v0.2.0\nplugins: [{module: \"a\\\"b\", version: v1.0.0}]", "not a module path"},
		{"version: v0.2.0\nplugins: [{module: -a, version: v1.0.0}]", "not a module path"},
		{"version: v0.2.0\nplugins: [{module: github.com/HardDie/cci-lint, version: v1.0.0}]", "cci-lint itself"},
		{"version: v0.2.0\nplugins: [{module: a.b/c, import: a.b/cd, version: v1.0.0}]", "not in the module"},
		{"version: v0.2.0\nplugins: [{module: a.b/c, import: \"a.b/c/\\n\", version: v1.0.0}]", "not a package path"},
		{"version: v0.2.0\nplugins: [{module: a.b/c}]", "plugins[0]: version: is required"},
		{"version: v0.2.0\nplugins: [{module: a.b/c, path: x}, {module: a.b/c, path: x}]", "plugins[1]: a.b/c is listed twice"},
		{
			"version: v0.2.0\nplugins: [{module: a.b/c, path: x}, {module: a.b/c, import: a.b/c/d, path: y}]",
			"plugins[1]: module a.b/c is listed with another",
		},
	}

	for _, tt := range tests {
		cfg, err := parse([]byte(tt.yaml))
		require.NoError(t, err, tt.yaml)
		require.ErrorContains(t, cfg.validate(), tt.want, tt.yaml)
	}
}

// The reference must be valid for the code and for the schema, which editors use.
func TestReferenceIsValid(t *testing.T) {
	root := filepath.Join("..", "..")

	data, err := os.ReadFile(filepath.Join(root, ".custom-cci.reference.yml"))
	require.NoError(t, err)

	cfg, err := parse(data)
	require.NoError(t, err)
	require.NoError(t, cfg.validate())
	assert.Equal(t, &Config{
		Version: "v0.2.0", Name: DefaultName, Destination: "bin",
		Plugins: []Plugin{
			{
				Module: "github.com/example/cci-plugins", Import: "github.com/example/cci-plugins/nogoto",
				Version: "v1.0.0",
			},
			{Module: "example.com/house-rules", Path: "./tools/house-rules"},
		},
	}, cfg)

	schema, err := jsonschema.NewCompiler().Compile(filepath.Join(root, "jsonschema", "custom-cci.jsonschema.json"))
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(data, &doc))
	require.NoError(t, schema.Validate(doc))

	doc["path"] = "x"
	require.Error(t, schema.Validate(doc))
}
