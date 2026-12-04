#!/bin/sh
# Install sshatlas from GitHub releases.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/seagalputra/sshatlas/main/scripts/install.sh | sh
#
# Environment variables:
#   VERSION                release version to install (default: latest), with or without "v"
#   INSTALL_DIR            directory to install the binary into
#   SSHATLAS_VERSION       same as VERSION
#   SSHATLAS_INSTALL_DIR   same as INSTALL_DIR
#   SSHATLAS_REPO          GitHub repository (default: seagalputra/sshatlas)
#   SSHATLAS_BASE_URL      base URL for release downloads (default: GitHub releases)
set -eu

REPO="${SSHATLAS_REPO:-seagalputra/sshatlas}"
BIN="sshatlas"
VERSION="${VERSION:-${SSHATLAS_VERSION:-}}"
INSTALL_DIR="${INSTALL_DIR:-${SSHATLAS_INSTALL_DIR:-}}"
BASE_URL="${SSHATLAS_BASE_URL:-https://github.com/${REPO}/releases/download}"

say() { printf '%s\n' "$*"; }
die() {
    printf 'install.sh: %s\n' "$*" >&2
    exit 1
}
need() { command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"; }

need curl
need tar
need uname
need awk
need mktemp

case "$(uname -s)" in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) die "unsupported operating system: $(uname -s)" ;;
esac

case "$(uname -m)" in
x86_64 | amd64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) die "unsupported architecture: $(uname -m)" ;;
esac

if [ -z "$VERSION" ]; then
    say "Resolving the latest ${BIN} release..."
    url=$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/${REPO}/releases/latest") ||
        die "cannot resolve the latest release"

    tag=${url##*/}
    case "$tag" in
    v[0-9]*) VERSION=${tag#v} ;;
    *) die "no published release found; build from source with 'make build'" ;;
    esac
fi
VERSION=${VERSION#v}

archive="${BIN}_${VERSION}_${os}_${arch}.tar.gz"
url="${BASE_URL}/v${VERSION}/${archive}"
checksums_url="${BASE_URL}/v${VERSION}/checksums.txt"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

say "Downloading ${url}"
curl -fsSL "$url" -o "$tmp/$archive" || die "download failed: $url"

say "Downloading checksums"
curl -fsSL "$checksums_url" -o "$tmp/checksums.txt" || die "cannot download checksums: $checksums_url"

expected=$(awk -v f="$archive" '$2 == f { print $1; exit }' "$tmp/checksums.txt")
[ -n "$expected" ] || die "no checksum listed for ${archive}"

if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum "$tmp/$archive" | awk '{ print $1 }')
elif command -v shasum >/dev/null 2>&1; then
    actual=$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')
else
    die "no SHA-256 tool found (need sha256sum or shasum)"
fi

[ "$expected" = "$actual" ] || die "checksum mismatch for ${archive}"

tar -xzf "$tmp/$archive" -C "$tmp" || die "cannot extract ${archive}"
[ -f "$tmp/$BIN" ] || die "archive does not contain ${BIN}"

if [ -z "$INSTALL_DIR" ]; then
    if [ -n "${HOMEBREW_PREFIX:-}" ] && [ -w "$HOMEBREW_PREFIX/bin" ]; then
        INSTALL_DIR="$HOMEBREW_PREFIX/bin"
    elif [ -w /usr/local/bin ]; then
        INSTALL_DIR=/usr/local/bin
    else
        INSTALL_DIR="$HOME/.local/bin"
    fi
fi

mkdir -p "$INSTALL_DIR" || die "cannot create ${INSTALL_DIR}"
if command -v install >/dev/null 2>&1; then
    install -m 0755 "$tmp/$BIN" "$INSTALL_DIR/$BIN" || die "cannot install to ${INSTALL_DIR}"
else
    cp "$tmp/$BIN" "$INSTALL_DIR/$BIN" && chmod 0755 "$INSTALL_DIR/$BIN" ||
        die "cannot install to ${INSTALL_DIR}"
fi

say "Installed ${BIN} ${VERSION} to ${INSTALL_DIR}/${BIN}"
case ":${PATH}:" in
*":${INSTALL_DIR}:"*) ;;
*) say "Note: ${INSTALL_DIR} is not in your PATH." ;;
esac
