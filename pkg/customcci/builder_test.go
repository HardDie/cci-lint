package customcci

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/HardDie/cci-lint/pkg/logutils"
)

func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	local := filepath.Join(dir, "my rules@2")
	require.NoError(t, os.Mkdir(local, 0o750))

	b := Builder{Dir: dir, Log: logutils.NewStderrLog(t.Output(), true)}
	cfg := &Config{Version: "v0.2.0", Plugins: []Plugin{
		{Module: "example.com/a", Import: "example.com/a/x", Version: "v1.0.0"},
		{Module: "example.com/a", Import: "example.com/a/y", Version: "v1.0.0"},
		{Module: "example.com/b/v2", Path: "my rules@2"},
	}}

	_, err := b.generate(cfg)
	require.ErrorContains(t, err, "plugins[2]: path: no Go module there")

	mod := filepath.Join(local, "go.mod")
	require.NoError(t, os.WriteFile(mod, []byte("module example.com/other\n"), 0o600))

	_, err = b.generate(cfg)
	require.ErrorContains(t, err, "is not the module example.com/b/v2")

	require.NoError(t, os.WriteFile(mod, []byte("// B.\nmodule example.com/b/v2\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(local, "go.sum"), []byte("sum"), 0o600))

	src, err := b.generate(cfg)
	require.NoError(t, err)

	f, err := parser.ParseFile(token.NewFileSet(), "main.go", src["main.go"], 0)
	require.NoError(t, err)

	var imports []string
	for _, i := range f.Imports {
		imports = append(imports, i.Path.Value)
	}

	assert.Equal(t, []string{
		`"os"`, `"github.com/HardDie/cci-lint/pkg/commands"`,
		`"example.com/a/x"`, `"example.com/a/y"`, `"example.com/b/v2"`,
	}, imports)

	assert.Contains(t, string(src["go.mod"]), "require github.com/HardDie/cci-lint v0.2.0\n"+
		"require example.com/a v1.0.0\n"+
		"require example.com/b/v2 v2.0.0\n"+
		`replace example.com/b/v2 => "`+filepath.ToSlash(local)+"\"\n")
	assert.Equal(t, "sum\n", string(src["go.sum"]))
}

func TestVersions(t *testing.T) {
	assert.Equal(t, "1.27.5", goVersion("go1.27.5 X:foo"))
	assert.Equal(t, "1.28", goVersion("go1.28rc1"))
	assert.Equal(t, "1.27", goVersion("devel go1.28-abcdef"))

	assert.Equal(t, "v0.0.0", placeholderVersion("example.com/a"))
	assert.Equal(t, "v3.0.0", placeholderVersion("example.com/a/v3"))
	assert.Equal(t, "v2.0.0", placeholderVersion("gopkg.in/a.v2"))

	assert.Equal(t, "v0.2.0-custom-cci", versionOf(&Config{Version: "v0.2.0", Name: DefaultName}))
	assert.Equal(t, "dev-custom-team", versionOf(&Config{Path: "x", Name: "team"}))
}

func TestInstall(t *testing.T) {
	dir := t.TempDir()
	src, target := filepath.Join(dir, "src"), filepath.Join(dir, "bin", "target")

	require.NoError(t, os.Mkdir(filepath.Dir(target), 0o750))
	require.NoError(t, os.WriteFile(src, []byte("new"), 0o600))
	require.NoError(t, os.WriteFile(target, []byte("old"), 0o600))
	require.NoError(t, install(src, target))

	data, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "new", string(data))

	require.Error(t, install(filepath.Join(dir, "missing"), target))

	left, err := os.ReadDir(filepath.Dir(target))
	require.NoError(t, err)
	assert.Len(t, left, 1)
}

func TestBuild_NoGo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	b := Builder{Dir: t.TempDir(), Log: logutils.NewStderrLog(t.Output(), true)}
	_, err := b.Build(t.Context(), &Config{
		Version: "v0.2.0", Name: "x", Destination: ".",
		Plugins: []Plugin{{Module: "example.com/a", Version: "v1.0.0"}},
	})
	require.ErrorContains(t, err, "needs Go and a C compiler: no go on PATH")
}
