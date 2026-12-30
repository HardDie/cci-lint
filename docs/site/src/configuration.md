# Configuration

cci-lint looks for `.cci-lint.yml` in the working directory and above. `.yaml`, `.toml` and `.json` work too.

```yaml
version: "1"

linters:
  enable:
    - function-length
    - include-cleaner
  settings:
    function-length:
      lines: 100
```

`cci-lint config verify` checks the file, and `cci-lint config path` tells which one is used.
Every key is in the [reference](reference.md).

Third-party directories and generated files are skipped by default; `-v` lists them.

## Presets

A preset sets linters, their settings and the format. Your own config wins over it.

```yaml
version: "1"
presets: [idtech]
```

| Preset | Style |
|---|---|
| `idtech` | id Software, as in Doom 3 |
| `google` | Google C++ Style Guide |

Presets for CERT C, MISRA C and the Linux kernel are on the page about [coding standards](standards.md).

## Your own C style

Many linters check rules of one code style. They are off until `linters.enable` names them:

```yaml
version: "1"
linters:
  enable: [banned-api, header-guard, switch-cases, yoda]
  settings:
    banned-api:
      identifiers:
        - pattern: ^BOOL$
          message: use bool
    header-guard:
      name: "{{PATH}}_"
```

See the [list of linters](linters.md) and their settings in the [reference](reference.md).

## Names and other checks of clang-tidy

Some linters are checks of clang-tidy with a name and settings of their own, such as `identifier-naming`, `use-nullptr` and `explicit-constructor`:

```yaml
version: "1"
linters:
  enable: [identifier-naming, use-nullptr]
  settings:
    identifier-naming:
      function:
        case: CamelCase
      struct:
        case: camelBack
        suffix: _t
```

clang-tidy runs once per file for all of them. A `.clang-tidy` of the project does not change their options.
Checks without such a linter are enabled in `linters.settings.clang-tidy.checks`.

Others are messages of cppcheck, such as `const-variable`, `shadowed-names` and `unused-value`. cppcheck also runs once per file for all of them. The settings of the `cppcheck` linter, such as `suppress`, do not change them.

## Rules for bugs

Rules such as `memory-leak`, `null-dereference`, `out-of-bounds` and `format-string` are checked by clang-tidy, cppcheck or both. If both find a problem on a line, it is one issue. A config that lists such rules does not need `clang-tidy` and `cppcheck` in `enable`.

If a tool has a message that cci-lint does not know yet, it is still shown, in yellow and with the note `[no rule for this message yet]`.

## Editor support

Editors with a YAML language server complete the keys with this first line:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/HardDie/cci-lint/main/jsonschema/cci-lint.jsonschema.json
```

## Layout of the code

The formatter `layout` has keys for indent, braces, line length and more:

```yaml
version: "1"
formatters:
  enable: [layout]
  settings:
    layout:
      max-line-length: 100
      indent: 4
      tabs: never
      braces: linux
      label-indent: 1
      clang-format:            # any other option of clang-format
        ReflowComments: Never
```

`cci-lint fmt` formats the code. `line-length` and `label-indent` use the same values, unless they have their own.

`cci-lint config clang-format > .clang-format` writes the layout for editors. Run it again after a change.

Presets use `layout` too, so a config can change single keys of it. Setting `base` drops the layout of the preset. If the project already has a `.clang-format`, it wins over a preset. To use only that file, enable `clang-format` instead of `layout`.

Presets used `clang-format` before. If your config names it next to a preset, cci-lint now stops with an error: write `disable: [layout]` instead of `disable: [clang-format]`, and move the style into `layout`. Also rename `clang-format` to `layout` in `nolint` comments and exclusions: there is no error for those.
