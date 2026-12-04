# sshatlas

**Your SSH config, mapped.**

A terminal UI for browsing your SSH hosts. `sshatlas` parses `~/.ssh/config`
(including `Include` files), lists every concrete host in config order, lets you
filter them, shows every option of a selected host, and hands the terminal to
`ssh` when you press enter. This release is browse-only; config management is on
the roadmap.

## Install

### Script

```sh
curl -fsSL https://raw.githubusercontent.com/seagalputra/sshatlas/main/scripts/install.sh | sh
```

The installer resolves the latest GitHub release and verifies its SHA-256
checksum. It becomes available with the first release (`v0.1.0`), and installs
into `$HOMEBREW_PREFIX/bin`, `/usr/local/bin`, or `~/.local/bin` — whichever is
writable. Set `INSTALL_DIR` to override.

### go install

```sh
go install github.com/seagalputra/sshatlas@latest
```

Requires Go 1.27.4 or newer.

### Nix

```sh
nix run github:seagalputra/sshatlas
```

## Usage

```sh
# browse the default config, ~/.ssh/config
sshatlas

# use a different config
sshatlas --config /path/to/ssh_config

# print the version
sshatlas --version
```

## Keys

| Key | Action |
| --- | --- |
| `enter` | Connect to the selected host |
| `/` | Filter hosts (alias, hostname, user, port, identity file) |
| `esc` | Clear the filter / close the current panel |
| `d` | Show every option of the selected host |
| `j` / `k` | Move the cursor or scroll the detail view |
| `g` / `G` | Jump to the top / bottom |
| `r` | Reload the config from disk |
| `?` | Toggle help (also shows parse warnings) |
| `q` | Quit |

Connecting suspends the TUI, runs `ssh -F <config> <alias>`, and restores the
TUI when the session ends. Passwords, 2FA prompts, host-key checks, agent
forwarding, and `ProxyJump` all work exactly as they do with `ssh`.

## What is listed

- Concrete `Host` aliases in config order.
- Hosts from top-level `Include` directives, expanded at the include's position
  and marked `[include]`.
- Multiple patterns on one `Host` line become separate rows.

Not listed as connections: wildcard patterns (`Host web-*`, `Host *`), negated
patterns (`!host`), and `Match` blocks. `Host *` and global options are still
used as inherited defaults in the detail view.

## Parser limitations

- `Include` inside a `Host` or `Match` block is ignored for listing (OpenSSH
  would merge those options into the surrounding context).
- `Match` blocks are not evaluated.
- Duplicate aliases keep the first definition (matching OpenSSH's first-value
  semantics) and produce a warning.
- Relative `Include` paths resolve against `~/.ssh`, like OpenSSH.
- Malformed lines are skipped and reported as warnings.

The current release does not write to any config file.

## Development

```sh
nix develop          # Go 1.27, gopls, gotools, golangci-lint, delve, openssh (GSSAPI-enabled)
make test            # go test ./...
make lint            # golangci-lint run
make fmt             # gofmt + nixfmt
make release         # cross-compiled archives + checksums in build/
nix build            # build the package
nix flake check      # validate the flake
```

The Nix input follows the `nixos-unstable` channel tarball, which avoids GitHub
API rate limits while still pinning an exact revision in `flake.lock`.

## License

MIT — see [LICENSE](LICENSE).
