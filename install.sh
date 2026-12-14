#!/bin/sh
# Install doorman without Homebrew.
#
# Downloads the release archive for this platform, verifies its SHA-256, and
# installs the binary to ~/.local/bin. No sudo, no daemon, no config.
set -eu

VERSION="1.0.3"
REPO="johnny-code-champion/doorman"

say() {
  printf '%s\n' "$*"
}

die() {
  printf 'doorman: %s\n' "$*" >&2
  exit 1
}

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
  x86_64|amd64) ARCH=amd64 ;;
  arm64|aarch64) ARCH=arm64 ;;
  *) die "unsupported architecture: $ARCH" ;;
esac

case "$OS-$ARCH" in
  darwin-arm64) SHA="bf5867f78395fc5110d91a2af7aa1735ae8cfafea424108fc66c2708acf8360f" ;;
  darwin-amd64) SHA="3a5bc74258d532e2270e565685ebb4f105b9efeb941605c2352071e5d5adfebe" ;;
  linux-amd64)  SHA="3537c3be95b3294ceeb24b5f4c387d446afcab536f10e4d17a7a272696c10bbb" ;;
  linux-arm64)  SHA="b8f1bc843dc8643f0ed34e4c9c1081d87f06c9e0ad4098eef79953ef04be2568" ;;
  *) die "unsupported platform: $OS-$ARCH" ;;
esac

ARCHIVE="doorman-v${VERSION}-${OS}-${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/v${VERSION}/${ARCHIVE}"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM

say "downloading doorman ${VERSION} for ${OS}-${ARCH}"
curl -fsSL "$URL" -o "$TMP/$ARCHIVE" || die "download failed: $URL"

if command -v sha256sum >/dev/null 2>&1; then
  printf '%s  %s\n' "$SHA" "$TMP/$ARCHIVE" | sha256sum -c - >/dev/null
else
  printf '%s  %s\n' "$SHA" "$TMP/$ARCHIVE" | shasum -a 256 -c - >/dev/null
fi || die "checksum mismatch"

tar -xzf "$TMP/$ARCHIVE" -C "$TMP" || die "could not unpack archive"

mkdir -p "${HOME}/.local/bin"
install -m 0755 "$TMP/doorman-${OS}-${ARCH}" "${HOME}/.local/bin/doorman"

say "installed: ${HOME}/.local/bin/doorman"
say "check: ${HOME}/.local/bin/doorman --version"

case ":${PATH}:" in
  *:"${HOME}/.local/bin":*) ;;
  *) say "note: ${HOME}/.local/bin is not on PATH" ;;
esac
