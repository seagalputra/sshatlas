# sshatlas

**Your SSH config, mapped.**

A terminal UI for browsing and editing your SSH hosts. `sshatlas` parses
`~/.ssh/config` (including `Include` files), lists every concrete host in config
order, lets you filter them, shows every option in a popup, adds, edits, and
deletes hosts, and hands the terminal to `ssh` when you press enter.

Host changes are written atomically. Comments, unknown options, includes, CRLF
line endings, file permissions, and symlinked configs are preserved.

## Install

### Script

```sh
curl -fsSL https://raw.githubusercontent.com/seagalputra/sshatlas/main/install.sh | sh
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
| `enter` | Connect, advance the add popup, or save the edit popup |
| `a` | Add a host (DSN popup, then optional alias) |
| `e` | Edit the selected host |
| `x` | Delete the selected host (confirm with `y`) |
| `d` | Show every option in a popup |
| `/` | Filter hosts (alias, hostname, user, port, identity file) |
| `esc` | Clear the filter or close the current popup |
| `tab` | Move between fields in the edit popup |
| `j` / `k` | Move the cursor or scroll the detail popup |
| `g` / `G` | Jump to the top / bottom |
| `r` | Reload the config from disk |
| `?` | Toggle help (also shows parse warnings) |
| `q` | Quit |

Adding a host takes a DSN such as `deploy@10.0.0.1:2222` or `prod`. The second
step asks for an optional alias; when left empty one is derived from the host
and port.

Connecting suspends the TUI, runs `ssh -F <config> <alias>`, and restores the
TUI when the session ends. Passwords, 2FA prompts, host-key checks, agent
forwarding, and `ProxyJump` all work exactly as they do with `ssh`.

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

## License

MIT — see [LICENSE](LICENSE).
