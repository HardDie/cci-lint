# Adding a Linter

Use `pkg/cclinters/linelength` as the template.

1. Create `pkg/cclinters/<name>/<name>.go` with a type that implements `linter.Linter` (`Name`, `Desc`, `Run`) and a `New(settings)` constructor.
2. If the linter has settings, add a struct to `pkg/config/linters_settings.go` and a field to `LintersSettings` with a `mapstructure:"<name>"` tag.
3. Add one entry to `pkg/lint/lintersdb/builder_linter.go`, in alphabetical order, with `WithSince` (next minor version), `WithURL` and `WithGroups`.
4. Add the name to `$defs.linterName` in `jsonschema/cci-lint.jsonschema.json`, and its settings under `linters.settings`.
5. Add the settings, with defaults in comments, to `.cci-lint.reference.yml`.
6. Write unit tests next to the linter. Add an e2e fixture case if the output format matters.
7. Run `mise run ci`.

## Wrapping an external tool

Use `pkg/cclinters/clangtidy` as the template.

1. Name the tool with `WithTools`; its path is in `lc.Tools`. Add `WithCompilerFlags` if results depend on compiler flags.
2. Call the tool for `lc.MainFiles()` with the entries of `lc.Flags.ForFile(file)`, each passed through `ForCheck()`.
3. Start processes only with `lc.Pool.Run`, in parallel with `toolrun.ForEach`.
4. Report compiler errors as `linter.Typecheck`, and add `lc.HiddenErrors(...)` for those in files that are not linted.
5. Return `lc.Reportable(issues)`, which drops foreign files and duplicates.
6. A tool that fails without a usable result is an error (`Output.Failure`), never "no issues".
7. Add an `integration_test.go` that uses `tooltest.Program`.

The registry tests fail if the entries are out of order, if metadata is missing, or if the schema does not list the linter.
