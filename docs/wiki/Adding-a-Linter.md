# Adding a Linter

Use `pkg/cclinters/linelength` as the template.

1. Create `pkg/cclinters/<name>/<name>.go` with `New(settings) *ccanalysis.Analyzer`. Pick the lowest load mode: `LoadTokens` gives `Pass.Src` and `Pass.Tokens()`, `LoadSyntax` also `Pass.Tree`. Walk the tree with `Tree.Reliable`, which leaves out code that the parser did not understand. `Run` is called for several files at once, so keep state in local variables.
2. If the linter has settings, add a struct to `pkg/config/linters_settings.go` and a field to `LintersSettings` with a `mapstructure:"<name>"` tag.
3. Add one entry to `pkg/lint/lintersdb/builder_linter.go`, in alphabetical order, through the `native` helper, with `WithSince` (next minor version), `WithURL` and `WithGroups`. A linter for one code style gets no group; add it to a preset in `pkg/config/presets/`.
4. Add the name to `$defs.linterName` in `jsonschema/cci-lint.jsonschema.json`, and its settings under `linters.settings`.
5. Add the settings, with defaults in comments, to `.cci-lint.reference.yml`.
6. Write tests with `analysistest`: files in `testdata/` with `// want "regexp"` comments on the lines that must be reported (`want:-1` or `want:+2` moves the line). `cci-lint debug parse` helps with files that do not parse. Add an e2e fixture case if the output format matters.
7. Run `mise run ci`.

If the linter knows a change that is right in all cases, report with `Pass.ReportFix`; `run --fix` makes it without asking.

## Wrapping an external tool

Use `pkg/cclinters/clangtidy` as the template.

1. Name the tool with `WithTools`; its path is in `lc.Tools`. Add `WithCompilerFlags` if results depend on compiler flags.
2. Call the tool for `lc.MainFiles()` with the entries of `lc.Flags.ForFile(file)`, each passed through `ForCheck()`.
3. Start processes only with `lc.RunTool`, in parallel with `toolrun.ForEachBy`. Name in `toolrun.Call` all that the tool reads: its output is cached.
4. Report compiler errors as `linter.Typecheck`, and add `lc.HiddenErrors(...)` for those in files that are not linted.
5. Return `lc.Reportable(issues)`, which drops foreign files and duplicates.
6. A tool that fails without a usable result is an error (`Output.Failure`), never "no issues".
7. Add an `integration_test.go` that uses `tooltest.Program`.

The registry tests fail if the entries are out of order, if metadata is missing, or if the schema does not list the linter.

## A check of clang-tidy as a linter

Add an entry to `NamedChecks` in `pkg/cclinters/clangtidy/named.go`: the name of the linter, a description, the check and its options. The registry takes it from there; do not add it to `builder_linter.go`. Set every option that the check has in the settings, so that no `.clang-tidy` file decides. Then do steps 2, 4 and 5 from above, and add code with the problem to `TestIntegration_Named`. All named linters run in one clang-tidy process.

## A message of cppcheck as a linter

Add an entry to `NamedChecks` in `pkg/cclinters/cppcheck/named.go`: the name of the linter, a description and the ids of its messages (`cppcheck --errorlist` lists them). An id belongs to one linter only. Then do steps 2, 4 and 5 from above, and add code with the problem to `TestIntegration_Named`. Messages that cppcheck gives only with `--inconclusive` can't be used, see ADR 019.

For a linter that both tools check, use the same name in both tables, and leave `Doc` empty in the one of cppcheck: see ADR 020.
