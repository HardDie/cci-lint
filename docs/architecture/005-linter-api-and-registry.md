# 5. Linter API, registry and plugins

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. Adding a linter must be as easy as in golangci-lint.
2. golangci-lint registers every linter in `pkg/lint/lintersdb/builder_linter.go`.
   1. `linter.NewConfig(x.New()).WithSince(...).WithURL(...)`.
   2. Other builder methods: `WithLoadForGoAnalysis`, `WithAutoFix`, `WithGroups`, `ConsiderSlow`.
   3. Entries are alphabetical; `nolintlint` is last.
3. golangci-lint plugins.
   1. Module plugins: `.custom-gcl.yml` builds a custom binary.
   2. Go plugins: `.so` files, not portable to Windows.

## Considered options

1. **Same registry and builder; native and external linters behind one interface**
   1. Won. One way to add, list, enable and test any linter.
2. **Separate systems for wrapped tools and native rules**
   1. Lost. Users would see two kinds of config and output.

## Decision

Use option 1.

1. Core interface in `pkg/lint/linter`.

```go
type Linter interface {
    Name() string
    Desc() string
    Run(ctx context.Context, lc *Context) ([]result.Issue, error)
}
```

2. Registration in `pkg/lint/lintersdb/builder_linter.go`.

```go
linter.NewConfig(clangtidy.New(&cfg.Linters.Settings.ClangTidy)).
    WithSince("v0.1.0").
    WithTool(tools.ClangTidy).
    WithLoadMode(linter.LoadCompileDB).
    WithGroups(config.GroupStandard).
    WithAutoFix().
    WithURL("https://clang.llvm.org/extra/clang-tidy/"),
```

3. Native linters use `pkg/ccanalysis`.

```go
var Analyzer = &ccanalysis.Analyzer{
    Name: "function-length",
    Doc:  "reports functions longer than the limit",
    Load: ccanalysis.LoadSyntax, // LoadTokens | LoadSyntax | LoadSemantic
    Run:  run,
}
```

4. External linters use a shared tool runner.
   1. Builds the command from config and the compilation database.
   2. Parses tool output (YAML fixes, XML, or text) into `result.Issue`.
5. Groups, like golangci-lint `linters.default`.
   1. `standard`: on by default.
   2. `fast`: no compile flags needed.
   3. `all`, `none`.
6. Steps to add a linter.
   1. Package `pkg/cclinters/<name>/` with `New(settings)`.
   2. Testdata in `pkg/cclinters/<name>/testdata/` with `// want "regexp"` comments.
   3. Settings struct in `pkg/config/linters_settings.go`, if any.
   4. One entry in `builder_linter.go`, alphabetical.
   5. Update `jsonschema/` and `.cci-lint.reference.yml`.
7. Plugins.
   1. Module plugins: `cci-lint custom` with `.custom-cci.yml`.
      1. Same fields as golangci-lint: `version`, `name`, `destination`, `plugins`.
      2. Builds a custom binary including the user's Go modules.
   2. Process plugins: any executable that speaks JSON on stdin and stdout.
      1. Language-agnostic; works on Windows.
      2. Declared under `linters.custom` with `type: process`.
   3. Go `.so` plugins are not supported.
8. Builder methods arrive with the stage that needs them.
   1. Now: `WithSince`, `WithURL`, `WithGroups`.
   2. `WithTool`, `WithLoadMode`, `WithAutoFix` come in stages 3 to 7.
9. Registry tests guard the rules.
   1. Entries must be alphabetical.
   2. Every linter needs `Since`, `URL` and a description.
   3. Linter names must match `$defs.linterName` in the JSON Schema.

## Consequences

### Positive

1. Native and wrapped linters share config, output and suppression.
2. The registry is one file to read.

### Negative and risks

1. `cci-lint custom` needs a C toolchain, because tree-sitter uses cgo.
2. Process plugins add an API to keep stable.

### Neutral

1. Formatters use the same pattern under `pkg/ccformatters`.
