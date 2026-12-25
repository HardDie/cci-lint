# Module Plugins

A module plugin is a Go package that registers a linter. `cci-lint custom` builds a cci-lint binary that contains it. For plugins in other languages see [Process Plugins](Process-Plugins). A complete example is `test/testdata/plugins/nogoto`.

## Write the plugin

```go
package nogoto

import (
	"github.com/HardDie/cci-lint/pkg/ccanalysis"
	"github.com/HardDie/cci-lint/pkg/lint/linter"
	"github.com/HardDie/cci-lint/pkg/plugin"
)

func init() { plugin.Register("no-goto", newLinter) }

type settings struct {
	AllowInMain bool `mapstructure:"allow-in-main"`
}

func newLinter(raw map[string]any) (*linter.Config, error) {
	var s settings
	if err := plugin.DecodeSettings(raw, &s); err != nil {
		return nil, err
	}

	return linter.NewConfig(ccanalysis.NewLinter(&ccanalysis.Analyzer{
		Name: "no-goto",
		Doc:  "Reports goto statements.",
		Load: ccanalysis.LoadTokens,
		Run:  func(p *ccanalysis.Pass) error { /* p.Reportf(pos, "...") */ return nil },
	})), nil
}
```

1. `plugin.Register` must run in `init`. The name, the `Name` of the analyzer and the key in `linters.custom` are the same.
2. `plugin.DecodeSettings` fills a struct from `linters.custom.<name>.settings`; a key without a field is an error.
3. The analyzer works like a built-in one: [Adding a Linter](Adding-a-Linter) explains the load modes and fixes. It is merged with the native linters, so a file is still parsed once. `Run` is called for several files at once.
4. Test it with `pkg/ccanalysis/analysistest`.
5. Results of analyzers are cached: they may depend only on the `Pass`, the settings, the files in `Analyzer.Inputs` and the answers of `Pass.FileExists`.
6. A linter that is not an analyzer implements `linter.Linter`. If it needs compiler flags, call `WithCompilerFlags` on its `linter.Config`.

The Go API may change between minor versions of cci-lint until v1.0.0: pin the version.

## Build and use the binary

`.custom-cci.yml` lists the plugins; `.custom-cci.reference.yml` has every key.

```yaml
version: v0.2.0
plugins:
  - module: example.com/nogoto
    path: ./tools/nogoto
```

```sh
cci-lint custom        # writes ./custom-cci
./custom-cci linters   # with the plugin declared in .cci-lint.yml
```

## How the build works

`pkg/customcci` writes a module into a temp dir: `main.go` imports the plugins and calls `commands.Main`; `go.mod` has a `require` for each module and a `replace` for each `path`. Then it runs one command, `go build -mod=mod`.

* There is no `go mod tidy`: it would also download what only the tests of the dependencies need.
* `go.sum` starts with the ones of local modules, so a build from local directories needs no network once the module cache is warm.
* `CGO_ENABLED=1` and `GOWORK=off` are set. `GOFLAGS`, `GOPROXY`, `GOPRIVATE` and `CC` of the user apply, but `-mod` in `GOFLAGS` does not.
* Go picks the highest version that any module asks for. If that makes cci-lint newer than `version`, the build fails; other dependencies may become newer.
* On Linux the binary uses the libc of the build machine; it is not static like the released one.
* `replace` directives in the `go.mod` of a plugin are ignored, as Go does for all dependencies.

Changing the signature of `commands.Main` breaks `cci-lint custom` for other versions: the template lives in the running binary, not in the version that is built.
