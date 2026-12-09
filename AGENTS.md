# AGENTS.md

Guidance for AI agents working on `sshatlas`, a Bubble Tea TUI for browsing and
connecting to hosts in an OpenSSH config.

## Layout

- `main.go` — version flag and composition root; wires the store into the TUI.
- `internal/ssh/` — OpenSSH client knowledge: lexer, parser, include
  resolution, config editing, and the `ssh` command invocation.
- `internal/tui/` — Bubble Tea model, popups, rendering, key handling, and SSH
  process execution.
- `Makefile`, `flake.nix` — build and development tooling.

## Commands

```sh
make test     # go test ./...
make lint     # golangci-lint run ./...
make fmt      # golangci-lint fmt + nixfmt flake.nix
make vet      # go vet ./...
```

Run `make test`, `make lint`, and `make fmt` before considering work finished.
The project targets Go 1.27 from `go.mod`; the Nix devShell pins the toolchain.

## Code conventions

- Initialize structs with **keyed fields**: `Host{Alias: "prod"}`, never
  `Host{"prod"}`. This also applies to anonymous structs in table tests.
  Exceptions: empty literals (`struct{}{}`) and generated code.
- In table tests, write each keyed entry **multiline** with one field per line
  and a trailing comma, e.g.
  `{ line: "Host foo", ... }` becomes a block ending in `},`. The newline is
  what makes `gofmt` keep it expanded; a trailing comma alone does not.
- Use `golangci-lint fmt` (gofumpt + goimports) rather than plain `gofmt`.
  Imports are grouped stdlib, third-party, then `github.com/seagalputra/sshatlas`.
- Keep error messages lowercase and without trailing punctuation, as in the
  existing code.
- Add or update tests for behavior changes.
- Prefer the standard library; do not add dependencies without a clear need.
- Commit subjects use conventional prefixes: `feat:`, `fix:`, `docs:`,
  `refactor:`, `test:`, `chore:`.

## Linting

`.golangci.yml` is the source of truth. It enables the standard linters plus
correctness, security, and style checks, and treats `golangci-lint fmt` as the
formatter. Do not add `//nolint` directives without a specific linter and an
explanation; the config enforces both.
