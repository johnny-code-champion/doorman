#!/bin/sh
# Install doorman without Homebrew.
#
# Downloads the release archive for this platform, verifies its SHA-256, and
# installs the binary to ~/.local/bin. No sudo, no daemon, no config.
set -eu

VERSION="1.1.1"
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
  darwin-arm64) SHA="763ffadc288b6c3f1bd042001f6fcde17a0e35498a03aabf287c22e70a902439" ;;
  darwin-amd64) SHA="78b3e99fb3f0d5048ae1a4904327e5a35e0950480fd5052b6718c651c577db78" ;;
  linux-amd64)  SHA="4111f852aef17fc2aa40147d6ba7f85447b1bd4596d9c94b8e9145f917444eb3" ;;
  linux-arm64)  SHA="dd3b4c463f5f215074f1cc903ec95455aa17852f0e2c769e7f4bfb4d69ca0ced" ;;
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
