#!/bin/sh
# Install doorman without Homebrew.
#
# Downloads the release archive for this platform, verifies its SHA-256, and
# installs the binary to ~/.local/bin. No sudo, no daemon, no config.
set -eu

VERSION="1.2.0"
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
  darwin-arm64) SHA="8ecfac6121cca38957e41898b7661a59f093d5639f06af3c20b460b0a753a01c" ;;
  darwin-amd64) SHA="6c02cd1325db53bbb26ca4d06d44c559678a7c8c216dc703f01689ce1e76800c" ;;
  linux-amd64)  SHA="2ef55ed564e1e71a8d5f98b935a688f7b8a77340b30865d8e8b28aa63ebe2e1b" ;;
  linux-arm64)  SHA="bc38fc5a58c96544955047fea23cf2173fa576d1a95d9e841d918993006a456e" ;;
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
