#!/bin/sh
# Install doorman without Homebrew.
#
# Downloads the release archive for this platform, verifies its SHA-256, and
# installs the binary to ~/.local/bin. No sudo, no daemon, no config.
set -eu

VERSION="1.1.0"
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
  darwin-arm64) SHA="eaf53d35f767b592f61ca8c3c7b84f069f25466c992ad49e0c2e91d0d2ab90be" ;;
  darwin-amd64) SHA="9499800a7f6bba8acae4d7e90e1daaa6630a9cad9948a66bfee42894ea73760b" ;;
  linux-amd64)  SHA="184de77aafc1ea1b7ee7defa9c2f7098ba6f32a106fb2568c89fd0a46acd09d7" ;;
  linux-arm64)  SHA="e472319a206b425b8b05905b62b001a5e82d2f39b5fa798ba95b8dca4e0979f3" ;;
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
