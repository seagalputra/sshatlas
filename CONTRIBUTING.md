# Contributing

Thanks for taking a look at `sshatlas`.

## Development setup

The project uses Nix for a reproducible toolchain:

```sh
nix develop
```

Without Nix you need Go 1.27.4+ and `golangci-lint`.

## Checks

Run these before opening a pull request:

```sh
make test
make vet
make lint
make fmt
```

`make build` produces `build/sshatlas`. `nix build` and `nix flake check` should
also pass if you use Nix.

## Pull requests

- Keep changes focused; one concern per pull request.
- Add or update tests for behavior changes.
- Update the README when user-facing behavior changes.
- Describe breaking changes explicitly.

## Commit messages

Short, imperative subjects such as `fix: handle empty Include paths` or
`feat: add host filtering`. Conventional prefixes (`feat:`, `fix:`, `docs:`,
`refactor:`, `test:`, `chore:`) keep the generated changelog readable.

## License

By contributing you agree that your changes are released under the MIT license.
