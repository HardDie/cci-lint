# Plugins

Your own rules run next to the built-in linters: with the same reports, `nolint` comments, exclusions and `--fix`.
Declare them in `linters.custom` and turn them on with `linters.enable` or `-E`.

## Programs

A program in any language can be a linter. It reads a JSON request from stdin and writes a JSON response to stdout.

```yaml
version: "1"
linters:
  enable: [no-printf]
  custom:
    no-printf:
      type: process
      path: python3
      args: [tools/no_printf.py]
      description: Reports calls of printf.
      settings:
        replacement: log_info
```

`path` is a name on `PATH`, or a path relative to the config file. The program runs in the directory of the config file, once for all files.

The request has the files and your settings:

```json
{
  "version": 1,
  "linter": "no-printf",
  "base_dir": "/home/me/project",
  "fix": false,
  "settings": {"replacement": "log_info"},
  "files": [{"path": "/home/me/project/src/main.c", "language": "c"}]
}
```

The response has the issues. `column`, `severity` and `fix` are optional:

```json
{
  "version": 1,
  "issues": [
    {
      "text": "do not call printf",
      "file": "src/main.c",
      "line": 12,
      "column": 3,
      "fix": {"edits": [{"start": 240, "end": 246, "new_text": "log_info"}]}
    }
  ]
}
```

- Exit with 0, also when there are issues. Another exit code means that the check failed.
- Write messages for people to stderr. `cci-lint run -v` shows them.
- `run --fix` makes the edits of `fix`. They are byte offsets in the file.
- With `compiler-flags: true` the request also has `main_files` with the compiler calls of each file.

The [full protocol](https://github.com/HardDie/cci-lint/blob/main/docs/wiki/Process-Plugins.md) has all fields and a complete Python example.

## Go modules

A linter in Go becomes a part of cci-lint. It has the syntax tree and the tokens of each file, like the built-in linters.
You build your own binary with it, which needs [Go](https://go.dev/dl) and a C compiler.

List the modules in `.custom-cci.yml`:

```yaml
version: v0.2.0            # of cci-lint, this one or later
name: custom-cci
destination: bin
plugins:
  - module: github.com/example/cci-plugins
    import: github.com/example/cci-plugins/nogoto   # if it differs from the module
    version: v1.0.0
  - module: example.com/house-rules
    path: ./tools/house-rules                       # a local directory
```

```sh
cci-lint custom      # writes bin/custom-cci
```

`--version`, `--name` and `--destination` win over the file, and `-v` shows what Go prints.

Then declare the plugin in `.cci-lint.yml` and use the new binary:

```yaml
version: "1"
linters:
  enable: [no-goto]
  custom:
    no-goto:
      type: module
      settings:
        allowed-labels: [cleanup]
```

```sh
bin/custom-cci run
```

[Module plugins](https://github.com/HardDie/cci-lint/blob/main/docs/wiki/Module-Plugins.md) shows how to write one.
All keys are in the [reference file](https://github.com/HardDie/cci-lint/blob/main/.custom-cci.reference.yml).
