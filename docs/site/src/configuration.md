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

## Editor support

Editors with a YAML language server complete the keys with this first line:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/HardDie/cci-lint/main/jsonschema/cci-lint.jsonschema.json
```
