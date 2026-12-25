# Silence issues

## In the code

```c
strcpy(a, b); // nolint:banned-api // the length is checked above
```

A directive on its own line covers the next declaration or statement.
The `nolintlint` linter reports directives that are malformed, unknown or suppress nothing.

## In the config

```yaml
version: "1"
linters:
  exclusions:
    paths:
      - ^src/legacy/
    rules:
      - path: ^test/
        linters: [function-length]
```

A rule drops issues that match all of its fields: `path`, `path-except`, `linters`, `text` and `source`.
