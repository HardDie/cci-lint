# 21. Formatter `layout` with keys of our own

* **Status:** Accepted
* **Date:** 2026-12-30
* **Authors:** @HardDie

---

## Context

1. The style of clang-format is a string inside our YAML.
   1. The JSON Schema can't check it.
   2. A config can't change one option of a preset: the string is replaced whole.
2. [020](020-rules-not-tools.md) says the config names rules, not tools.
   1. It covers linters only.
3. Some values are written twice.
   1. `ColumnLimit` and `line-length.max` are one rule.
4. `label-indent` and clang-format disagree on labels of `goto`.
   1. It needs an exclusion, and `run --fix` after `fmt`.
5. Tried with clang-format 23.1.8:
   1. `IndentGotoLabels` puts a label in column 0 or one level out, never at 1 space.
   2. An option given twice in `--style` is an error.
   3. An unknown option is an error.
   4. An inline style wins over a `.clang-format`.

## Considered options

1. **Formatter `layout`, clang-format does the work**
   1. Won. Checked keys, and a proven engine.
2. **Keep only the style string**
   1. Lost. Nothing in the context gets better.
3. **A key for every option of clang-format**
   1. Lost. Over 100 options that change with each version.
4. **A formatter of our own**
   1. Lost. Breaking long lines well is years of work.

## Decision

Use option 1.

1. Keys of `formatters.settings.layout`:

| Key | Values | Option of clang-format |
|---|---|---|
| `base` | `llvm` (default), `google`, `gnu`, … | `BasedOnStyle` |
| `max-line-length` | columns, 0 is no limit | `ColumnLimit` |
| `indent` | columns | `IndentWidth` |
| `continuation-indent` | columns, default is `indent` | `ContinuationIndentWidth` |
| `tabs` | `never`, `always` | `UseTab` |
| `tab-width` | columns, default is `indent` | `TabWidth` |
| `braces` | `attach`, `linux`, `allman`, …, `custom` | `BreakBeforeBraces` |
| `insert-braces` | bool | `InsertBraces` |
| `indent-case` | bool | `IndentCaseLabels` |
| `label-indent` | spaces | none, see item 5 |
| `short-forms` | list of what may stay on one line | `AllowShort…OnASingleLine` |
| `qualifiers` | `left`, `right`, `leave` | `QualifierAlignment` |
| `pointers` | `left`, `right` | `PointerAlignment` |
| `sort-includes` | bool | `SortIncludes` |
| `include-groups` | list of `match` and `group` | `IncludeCategories`, `IncludeBlocks` |
| `max-empty-lines` | number | `MaxEmptyLinesToKeep` |

2. A key that is not set keeps the value of `base`.
   1. `short-forms: []` allows none.
   2. Its items: `functions`, `inline-functions`, `ifs`, `loops`, `blocks`, `enums`, `case-labels`.
3. `clang-format` inside `layout` is a table for all other options.
   1. It has the names and values of clang-format.
   2. An option that has a key of ours is an error that names the key.
   3. As a table, it merges with a preset option by option.
   4. The table of such options is `config.LayoutOptions`.
4. What wins over what:
   1. `layout` wins over a `.clang-format` by default.
   2. `prefer-clang-format-file: true` turns that around; presets set it.
   3. An exported file (item 7) never wins: its first line has a marker.
5. `label-indent` is a step after clang-format.
   1. It finds labels in the syntax tree, like the linter `label-indent`.
   2. It skips code between `clang-format off` and `clang-format on`.
   3. `run` compares files with the result of both steps, so no exclusion is needed.
   4. It does not run where a project's `.clang-format` wins.
   5. Unlike the linter, it moves labels in functions that the parser reads only in part.
   6. It moves only what clang-format has put in column 0.
      1. In C++ read as C, `a::f()` looks like a label.
   7. Comments right above a label move with it.
      1. clang-format aligns them, so the next run would move them.
   8. It leaves files of `.clang-format-ignore` alone.
6. Linters take shared values from the settings of `layout`.
   1. `line-length`: `max` and `tab-width`.
   2. `label-indent`: `spaces`.
   3. A value set for the linter wins.
   4. It also works with `layout` disabled, so presets need each value once.
   5. `max-line-length: 0` says nothing to `line-length`.
7. `cci-lint config clang-format` prints the style as a `.clang-format`, for editors.
   1. A comment in it names what clang-format can't do, such as `label-indent`.
8. The formatter `clang-format` stays, for projects with a `.clang-format`.
   1. Both formatters enabled is an error.
   2. So are its settings or `disable: [clang-format]` while `layout` is enabled.
      1. Configs with presets had them; they must not lose effect in silence.
9. Issues have the name `layout`; so do `nolint` and exclusions.
10. The program is still set up in `tools.clang-format`.
11. Presets use `layout`.
    1. `TestIntegration_PresetsStay` compares all options with those of the old strings.
12. A config or preset that sets `base` drops the layout of the presets before it.
    1. Otherwise `[idtech, google]` would be the style of Google with tabs.

## Consequences

### Positive

1. A typo in a key fails `config verify` and shows in the editor.
2. A config can change one value of a preset.
3. `fmt` alone gives the final layout.

### Negative and risks

1. Item 11 breaks configs that use a preset and name `clang-format`.
   1. The error of item 8 says what to change; the release notes too.
   2. `nolint` and exclusions there that name `clang-format` stop working, without an error.
2. An exported file gets old when the config changes.
3. Editors do not apply `label-indent`.
4. Options in the `clang-format` table depend on the version of the tool.

### Neutral

1. All of it is one formatter: a formatted file does not tell which rule changed a line.
