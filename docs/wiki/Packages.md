# Packages

## Run flow

`cci-lint run` goes through these packages in order:

1. `pkg/commands` parses flags (cobra) and calls `config.Load`.
2. `pkg/config` finds `.cci-lint.{yml,yaml,toml,json}` upward from the working directory, decodes it into `map[string]any`, validates the map against the embedded JSON Schema (`jsonschema/`), then decodes it strictly (mapstructure, `ErrorUnused`) over `config.NewDefault()`. CLI flags are applied afterwards, only when the user set them.
3. `pkg/lint/lintersdb` builds every linter (`builder_linter.go`) and computes the enabled set: the `linters.default` group, plus `enable`, minus `disable`.
4. `pkg/fsutils` expands the path arguments into absolute, sorted C/C++ file paths, skipping hidden directories.
5. `pkg/lint` (`Runner`) runs the enabled linters in parallel, bounded by `run.concurrency`. A failing or panicking linter does not stop the others; its error is reported and the exit code becomes 3.
6. `pkg/result/processors` rewrites the issue list: `path_prettifier` (relative paths), then `sort_results`.
7. `pkg/printers` writes text and/or JSON to stdout, stderr or files.
8. `pkg/exitcodes` maps the outcome to the process exit code.

## Package list

| Package | Role |
|---|---|
| `cmd/cci-lint` | `main`; fills version info from ldflags or Go build info |
| `pkg/commands` | cobra commands: `run`, `linters`, `config path`, `config verify`, `version`; hidden `debug parse` |
| `pkg/config` | config structs, loader, schema validation |
| `jsonschema` | embedded `cci-lint.jsonschema.json` |
| `pkg/lint/linter` | `Linter` interface, `Context`, registry entry `Config` |
| `pkg/lint/lintersdb` | registry and enabled-set logic |
| `pkg/lint` | `Runner` |
| `pkg/cclinters/<name>` | one package per linter |
| `pkg/result` | `Issue` |
| `pkg/result/processors` | issue processors |
| `pkg/printers` | output formats |
| `pkg/fsutils` | source file discovery |
| `pkg/logutils` | leveled stderr logger |
| `pkg/exitcodes` | exit codes and `ExitError` |
| `pkg/ccsyntax` | tree-sitter C/C++ parsing (cgo); `Tree`, `Problems` (ERROR/MISSING nodes), `Stats`, `BlankConstantConditionals` |
| `pkg/parsestats` | per-file parse stats for `cci-lint debug parse` (Stage 2 spike) |
