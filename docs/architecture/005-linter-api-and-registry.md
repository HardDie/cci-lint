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
    WithTools("clang-tidy").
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
    Load: ccanalysis.LoadSyntax, // or LoadTokens; LoadSemantic is reserved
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
   1. Now: `WithSince`, `WithURL`, `WithGroups`, `WithTools`.
   2. `WithLoadMode`, `WithAutoFix` come in stages 3 to 7.
9. Registry tests guard the rules.
   1. Entries must be alphabetical.
   2. Every linter needs `Since`, `URL` and a description.
   3. Linter names must match `$defs.linterName` in the JSON Schema.
10. The tool runner is `pkg/toolrun`.
    1. One `Pool` per run limits all work: [016](016-result-cache.md) item 12.
    2. Its size is `run.concurrency`.
    3. An exit code is a result; only a crash or a failed start is an error.
    4. Clang, gcc and clang-tidy text share one parser.
11. Files given to tools.
    1. Sources are main files; headers are checked through them.
    2. With headers only, each header is a main file.
    3. A header that no linted source includes is not checked by them.
    4. Issues outside the linted files are dropped.
    5. Repeated issues from shared headers are reported once.
12. Compiler errors are reported as `typecheck`, as in golangci-lint.
    1. They mean wrong flags or broken code.
    2. One is kept per position, whichever tool met it.
    3. An error in a file that is not linted moves to line 1 of the main file.
    4. `typecheck` is not a linter and can't be disabled.
    5. cppcheck errors stay `cppcheck`: it stops at valid code too.
13. Linters of the `standard` group.
    1. `clang-tidy`, `compiler-warnings`, `cppcheck`, `line-length`.
    2. `include-cleaner` is off: it is noisy on an untouched project.
    3. `fast` has `line-length` only.
14. `WithCompilerFlags` marks linters that need flags: [003](003-compilation-database.md) item 12.
15. clang-tidy.
    1. Without `Checks` in a `.clang-tidy`, `clangtidy.DefaultChecks` apply.
    2. Compiler warnings are left to `compiler-warnings`.
    3. `HeaderFilterRegex` is overridden; `ExcludeHeaderFilterRegex` is honored.
    4. `check-options` go into a config file that inherits from `.clang-tidy`.
    5. `--fix` never renames: files that are not linted would break.
    6. Checks that report common C idioms are off by default.
       1. Examples: flags in enums, `if (strcmp(a, b))`.
16. compiler-warnings.
    1. Runs the compiler of the database entry.
       1. A project can thus choose a program that cci-lint runs.
    2. Without a database: the first of clang, gcc, cc on `PATH`.
    3. `-Wno-X` of the build stays off, unless the settings name X.
    4. `cl` is not supported; those files are skipped with a warning.
    5. clang-cl is supported.
17. cppcheck.
    1. One process per compiler call, with explicit arguments.
       1. `--project` refuses headers and ignores `-x`.
    2. Predefined macros of the target compiler are added.
    3. `unusedFunction` runs once over all linted files.
       1. Linting a part of the project gives false reports.
    4. After a syntax error, a second try runs without `__attribute__`.
       1. `__has_feature` and the like are 0 in it.
    5. A warning counts the files that cppcheck gave up on.
       1. Typical causes: a missing `-D`, or an `#error` about system headers.
    6. System headers are not read: they break cppcheck.
    7. After an `#error`, the build's compiler prints the macros of system headers.
       1. cppcheck gets those that project files test in `#if`.
       2. Only for calls from a database; `cl` is not asked.
       3. A header in the project's include directories is never a system one.
    8. A header with non-ASCII characters in code is left out by cppcheck.
       1. A second warning counts the files checked without such headers.
18. include-cleaner.
    1. The tool gives no line for a missing include; line 1 is used.
    2. Internal system headers are never suggested.
    3. If the tool suggests one, unused `<...>` includes of that file are dropped.
       1. Following that advice can break the build.
19. Formatters: `pkg/ccformatters`.
    1. Interface: source in, formatted source out.
    2. An adapter makes each one a linter for `run`.
    3. `fmt` writes files; `run` only reports.
20. Native linters: `pkg/ccanalysis`.
    1. `New(settings)` returns an `Analyzer`; `ccanalysis.NewLinter` wraps it.
    2. `run` merges all of them into one linter.
       1. Each file is read, lexed and parsed once.
    3. They look at every linted file, headers included.
    4. A panic in one file is an error; the other files go on.
    5. All are in the `fast` group; only `line-length` is in `standard`.
21. Native linters count what is written.
    1. Macros are not expanded.
    2. All `#if` branches in a function count.
    3. A lambda belongs to the function around it.
    4. A function with a parse problem inside is skipped.
       1. One warning per run says how many; `-v` lists them.
       2. Code that does not look like a function at all is not counted.
    5. `recursive-suffix` does not count calls in a lambda: it may run later.
22. `banned-api` in C++ guesses overloads.
    1. A call with a class object as first argument is not reported.
    2. The type must be visible in the file.
23. `misspell` uses the word list of `golangci/misspell`.
    1. Only comments and strings are checked.
    2. Wrong entries of that list are corrected in the package.
24. Linters for one code style are in no group.
    1. Presets or `linters.enable` turn them on.
    2. This is an exception to item 20.4.
    3. `class-header`, `file-name`, `float-literal`, `function-header`.
    4. `member-order`, `overloads`, `recursive-suffix`, `void-params`.
25. What the style linters check.
    1. `float-literal --fix` adds digits, never the suffix: that changes the value.
    2. `void-params --fix` works in C++ only.
       1. In C, `(void)` can break callers that pass arguments.
    3. `function-header` checks source files, not headers.
    4. `class-header` does not check the text; one header may cover a group.
    5. `member-order` counts variables, methods and friends.
       1. Types and macros may stand anywhere.
    6. `file-name` reports a file that is mostly one class.
       1. `FooLocal` and `FooImpl` may live in `Foo.*`.
26. Plugins: `linters.custom` in the config.
    1. `lintersdb.PluginBuilder` adds them to the registry.
    2. They are in no group; `default: all` includes them.
    3. A built-in name can't be used.
27. Module plugins.
    1. A Go package calls `plugin.Register` in its `init`.
    2. It returns a `linter.Config`, like a built-in linter.
    3. `cci-lint custom` generates a `main` package in a temp module.
       1. No clone of the repository; it needs `go` and a C compiler.
       2. The `main` calls `commands.Main`; its signature must stay.
    4. `path` in `.custom-cci.yml` builds from a local checkout.
       1. It is ours; golangci-lint does not have it.
    5. The version of the binary ends with `-custom-<name>`.
28. Process plugins: one process for all files of a run.
    1. Request: `version`, `linter`, `base_dir`, `fix`, `settings`, `files`.
    2. `compiler-flags` adds `main_files` with the calls of each file.
       1. In diff mode they may be outside of `files`.
       2. Flags that write files are removed.
    3. Response: `version`, `issues`, `error`.
    4. One invalid issue rejects the response; unknown fields are ignored.
    5. A non-zero exit fails the run; valid issues stay.
    6. A plugin runs with the rights of the user, like a compiler.
    7. Protocol: `docs/wiki/Process-Plugins.md`.
29. `dupl` compares all linted files with each other.
    1. So it is not a `ccanalysis` linter.
    2. Only code in functions counts, in whole statements.
    3. Tokens must be equal; renamed copies are not found.
    4. In diff mode, copies in unchanged files are not seen.
30. `repeated-literals` counts strings per file.
    1. Formats, messages, tables, attributes and directives don't count.
    2. Numbers are off by default: equal ones are often chance.
31. More linters of item 24, for `linux-kernel` ([011](011-coding-standard-presets.md)).
    1. `checkpatch`, `comment-style`, `local-vars`.
    2. `macro-style`, `typedef-style`.
32. What they check.
    1. `typedef-style` judges what the new name is.
       1. `typedef struct a *b` is a pointer.
       2. Function pointers are never reported.
    2. `local-vars` counts names in all `#if` branches and lambdas.
    3. `macro-style` reports only what is surely several statements.
    4. `comment-style --fix` changes only comment marks and where they stand.
33. `checkpatch`.
    1. Needs Perl and the script of a kernel tree.
    2. C files only, one process per file.
    3. File names are quoted: the script gives them to a shell.
    4. Checks that need the tree or git do not run.
34. Rules for C code styles: settings, or linters of item 24.
    1. The defaults of existing linters do not change.
    2. A wrapped tool may have a similar check.
       1. Ours need no compiler flags, no Python and no Perl.
35. New settings of existing linters.
    1. `banned-api` `identifiers`: every token counts, in all `#if` branches.
       1. The text of `#error`, `#warning` and `#pragma` does not.
    2. `file-name` `pattern`: the name with its extension, not the directories.
       1. It has no exceptions; `_local` files are checked too.
    3. `header-guard` `name`: only for a guard that works.
       1. A header outside of the config's directory has no `{{PATH}}`, only its name.
    4. `function-length` `loops`: `do { } while (0)` is not a loop.
36. More linters of item 24: exact rules for C styles.
    1. `condition-complexity`, `conditional-code`, `enum-values`, `file-length`.
    2. `include-style`, `switch-cases`, `yoda`.
37. What they check.
    1. `yoda`: a name in upper case is a constant.
       1. `--fix` works in C only; operators of C++ can be overloaded.
       2. No fix where a macro may be: a call or a name in upper case.
    2. `enum-values` has no fix.
       1. The first name may be a macro with a list, from another header.
    3. `switch-cases` is quiet where a macro may hide a jump.
    4. `condition-complexity` counts a whole logical expression.
       1. Arguments, indexes, lambdas and nested `?:` are conditions of their own.
    5. `include-style` never looks at the disk.
       1. `threads.h` is left out: projects have their own.
    6. `file-length` reports at line 1, so an old long file is quiet in diff mode.
    7. `conditional-code` reports one issue per outermost `#if`.
       1. An `#if` that cuts through the braces is not in the function.
38. More linters of item 24: structure of files and declarations.
    1. `declaration-place`, `doxygen`, `section-order`.
    2. New settings: `comment-style`, `macro-style`, `typedef-style`.
39. What they check. All see one file at a time.
    1. `typedef-style`: `require`, `same-name`, `no-keyword` and `keyword` are for C only.
       1. The typedef of an opaque type may be in its header, so a source is quiet then.
    2. `declaration-place`: bodies in a class are always fine.
       1. `extern "C"` alone is no `extern` of a source.
    3. `section-order` reports the fewest items that have to move.
       1. An item that can't move, because of a name it needs, is quiet.
    4. `doxygen`: one comment per name and file is enough.
       1. It can't know if a header declares a function of a source.
    5. `comment-style` `scripts` judges letters, not words.
       1. So it tells Russian from English, but not German.
       2. Comments that are not in UTF-8 are skipped.
    6. `macro-style` does not expand macros, and knows only those of the file.
       1. `arguments` is quiet if the macro uses the argument exactly once.
       2. `unknown-names` also reports globals of other headers.
40. More linters of item 24: heuristics.
    1. `alloc-style`, `commented-code`, `goto-cleanup`.
    2. `pointer-checks`, `single-exit`, `zero-init`.
41. What they check, and how sure they are.
    1. They follow the source order or the statements, not the values.
    2. False reports were measured on the Stage 2 corpus: `docs/spikes/stage-15-heuristics.md`.
    3. Two settings are off by default, as few of their reports are bugs.
       1. `zero-init` `uninitialized` and `pointer-checks` `parameters`.
    4. `single-exit` counts returns after the call, not all of them.
       1. The return after a failed call does not count.
    5. `goto-cleanup` `early-exit` needs `labels` to see all cleanups.
       1. Else only skipped calls such as `free` and `close` count.
    6. `zero-init` has no fix: `{0}` need not clear the padding.
42. Checks of the scripts next to ours.

| Ours | `checkpatch.pl` | MISRA addon | Difference |
|---|---|---|---|
| `yoda` | `CONSTANT_COMPARISON` | | The script knows `never` only |
| `comment-style` `marks` | `C99_COMMENTS` | | The script knows `block` only |
| `macro-style` `parentheses` | `MACRO_ARG_PRECEDENCE` | 20.7 | They do not check the whole replacement |
| `macro-style` `arguments` | `MACRO_ARG_REUSE` | | The script looks at the definition, not at the uses |
| `declaration-place` | `AVOID_EXTERNS` | | The script does not look at bodies in headers |
| `alloc-style` `no-cast` | `UNNECESSARY_CASTS` | | The script knows the kernel functions too |
| `switch-cases` | | 16.3 | The addon does not look at code before the first case |
| `goto-cleanup` | | 15.1, 15.2 | The addon has no rule for labels and early exits |
| `single-exit` | | 15.5 | The addon reports every function with two returns |
    1. No script check covers one of ours in full.
    2. The presets do not enable ours; notes in the coverage maps name them.

43. More linters after golangci-lint: names, numbers and text.
    1. `ascii-names`, `bidi-chars` and `repeated-words` are in the `fast` group.
    2. `global-vars` and `magic-numbers` are in no group: C code has very many of both.
44. What they check.
    1. `bidi-chars` looks at all bytes of a file, not at tokens.
       1. The marks U+200E, U+200F and U+061C are allowed.
    2. `ascii-names` reports a name once per file, and names the character.
       1. Comments are the work of `comment-style` with `scripts`.
    3. `repeated-words` has a fix for words such as `the`, in comments only.
       1. A string is part of the program; other words may be right twice.
       2. On two lines, only words such as `the` and `of` count.
       3. It shares the reading of comments and strings with `misspell`: `internal/prose`.
    4. `global-vars` reports definitions, not `extern` declarations.
       1. A `const` typedef is known only in the same file; a macro for `const` never.
       2. A variable with an attribute after its name is not seen.
    5. `magic-numbers` looks at functions only.
       1. A number that is the whole first value of a variable has a name.
       2. Tables in braces are not reported.
       3. Arguments of calls count, also in the value of a constant.
    6. Reports on real code: `docs/spikes/stage-16-names-and-numbers.md`.
45. `run.no-return` names functions of the project that do not return, such as `die`.
    1. `alloc-style`, `pointer-checks` and `switch-cases` share it: `internal/noreturn`.
    2. It is in `run`, like `macros`: a fact about the code, not a taste.
    3. A `noreturn` in another file is never seen; hence the setting.
46. More settings for C styles; all are off by default.
    1. `typedef-style` `keyword` is the opposite of `no-keyword`.
       1. It knows only typedefs of the same file.
    2. `declaration-place` `static-inline` is for C only.
       1. An unknown macro such as `ID_INLINE` may have `static` in it, so it is quiet.
    3. `macro-style` `functions` reports a macro only if a function can do the same.
       1. It is quiet about types as arguments, `#`, `return` and `__LINE__`.
       2. It is quiet about names that the file does not know: `unknown-names` has them.
       3. Uses as a constant in another file are not seen; hence `ignore-functions`.
    4. `comment-style` `marks: by-length` counts lines with text.
       1. Doxygen comments and lines for tools do not count.
       2. No fix where it would join two comments.
    5. Reports on real code: `docs/spikes/stage-15-heuristics.md`.
47. Native linters have rules of their own.
    1. What a wrapped tool or formatter can do is no reason to leave a rule out.
    2. Where the two disagree, the reference config says so.
    3. First case: `label-indent`, which `clang-format` may undo.
       1. It sets one indent for all labels of `goto`, with a fix.
       2. The formatter `layout` puts them in the same place: [021](021-layout-formatter.md).
48. `include-order` groups local, project and system headers.
    1. The name decides the group.
       1. Project headers come from the regexes in `project`.
       2. `"name.h"` in `name.c` is always local.
    2. It reports project headers in quotes.
       1. Standard headers in quotes stay with `include-style`.
    3. Each `#if` branch has an order of its own.
    4. A repeated include counts only if the first one is always there.
    5. No fix: a header may need the ones above it.
    6. `detect` looks for the header next to the file.
       1. Compilers look there first for a name in quotes.
       2. Not there: it comes from `-I`, so it is a project header.
       3. Linux kernel: 81% of the names in quotes are next to the file.
       4. git keeps shared headers at the root; hence off by default.
    7. `<name.h>` next to a source needs quotes, with `detect`.
       1. `<dir/name.h>` and `<>` in headers may mean another file.
    8. `local` has regexes for local headers and wins over `project`.
    9. `overrides` change the settings per path.
       1. A header can be local in one program and shared for others.
    10. `detect` also takes the headers of the same module for local ones.
       1. `module-dirs` side by side are one module, such as `src/` and `inc/`.
       2. The nearest one above the file counts.
       3. Directories above the config do not count.
38. Checks of clang-tidy with a name of their own: [018](018-named-clang-tidy-linters.md).
39. Messages of cppcheck with a name of their own: [019](019-named-cppcheck-linters.md).

## Consequences

### Positive

1. Native and wrapped linters share config, output and suppression.
2. The registry is one file to read.

### Negative and risks

1. `cci-lint custom` needs a C toolchain, because tree-sitter uses cgo.
2. Process plugins add an API to keep stable.
3. Clang tools need the target and headers of a cross compiler.
   1. cci-lint asks gcc for them: [003](003-compilation-database.md) item 19.

### Neutral

1. Formatters use the same pattern under `pkg/ccformatters`.
