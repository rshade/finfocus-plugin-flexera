## 1. Port handling

- [x] 1.1 Add a failing test for `--port`, `FINFOCUS_PLUGIN_PORT` and the OS-assigned port.
  Verify: `go test ./cmd/...` fails before the change.
- [x] 1.2 Parse `--port`, bind, and announce `PORT=<n>`.
  Verify: `make test` and `golangci-lint run ./...` pass.

## 2. Docs and host check

- [x] 2.1 Replace the fixed port in README.md and CLAUDE.md.
  Verify: `grep -rn 50051 README.md CLAUDE.md` finds nothing.
- [x] 2.2 Launch through FinFocus core.
  Verify: `finfocus plugin conformance --category protocol --expected-name flexera <binary>`
  passes the three `Name_*` host checks.
