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

## Editor support

Editors with a YAML language server complete the keys with this first line:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/HardDie/cci-lint/main/jsonschema/cci-lint.jsonschema.json
```
