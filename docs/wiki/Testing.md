# Testing

| Layer | Where | Command |
|---|---|---|
| Unit | next to the code (`*_test.go`) | `mise run test` |
| E2E | `test/` (build tag `e2e`) | `mise run test:e2e` |

E2E tests build the binary once in `TestMain`, copy a fixture from `test/testdata/projects/` into a temp dir (so no parent config is picked up), run the binary there and compare stdout with `test/testdata/golden/`.

After an intended output change, run `mise run test:e2e:update` and review the golden diff.

Output is normalized on Windows (backslashes, CRLF) before comparison, and `.gitattributes` forces LF in the repo.

`pkg/ccsyntax` links tree-sitter through cgo, so tests need a C compiler on `PATH`. `mise.toml` sets `CGO_ENABLED=1`; CI installs gcc from MSYS2 UCRT64 on Windows.
