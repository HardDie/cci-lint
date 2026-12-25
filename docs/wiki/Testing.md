# Testing

| Layer | Where | Command |
|---|---|---|
| Unit | next to the code (`*_test.go`) | `mise run test` |
| Integration | `integration_test.go` next to the code, `test/external_e2e_test.go` (build tag `integration`) | `mise run test:integration` |
| E2E | `test/` (build tag `e2e`) | `mise run test:e2e` |

E2E tests build the binary once in `TestMain`, copy a fixture from `test/testdata/projects/` into a temp dir (so no parent config is picked up), run the binary there and compare stdout with `test/testdata/golden/`.

Integration tests run the real pinned tools from the user's cache and download missing ones (`pkg/tools/tooltest`). The golden file of `test/external_e2e_test.go` is rewritten with `go test -tags e2e,integration -run TestExternal ./test/ -update`; it changes when a pinned tool version changes. Unit tests of wrapped linters replace `toolrun.Pool.Exec` and parse recorded output from `testdata/`.

After an intended output change, run `mise run test:e2e:update` and review the golden diff.

Output is normalized on Windows (backslashes, CRLF) before comparison, and `.gitattributes` forces LF in the repo.

`pkg/ccsyntax` links tree-sitter through cgo, so tests need a C compiler on `PATH`. `mise.toml` sets `CGO_ENABLED=1`; CI installs gcc from MSYS2 UCRT64 on Windows.

The printers have golden files of their own in `pkg/printers/testdata`; `UPDATE_GOLDEN=1 mise exec -- go test ./pkg/printers` rewrites them.

`CCI_LINT_E2E_BINARY=/abs/path/cci-lint` makes the e2e tests run that program and not build one; `release.yml` uses it to test the released archives. `test/install_e2e_test.go` runs `install.sh` against a fake release page. The package files of `scripts/release` have golden files; `UPDATE_GOLDEN=1 mise exec -- go test ./scripts/release` rewrites them.
