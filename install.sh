#!/bin/sh
# Install doorman without Homebrew.
#
# Downloads the release archive for this platform, verifies its SHA-256, and
# installs the binary to ~/.local/bin. No sudo, no daemon, no config.
set -eu

VERSION="1.0.4"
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
  darwin-arm64) SHA="d084f01bf0d046737a7c1bc1a08867673fd6251301c83fba3c77fd1fc4b68d2b" ;;
  darwin-amd64) SHA="61c9a880cd8e00cf38cfd2e5887f042930fb62fb09e8a335f853780ef7980a2c" ;;
  linux-amd64)  SHA="4ce31e1ca48abbecdf29646815c17bf7a50e524da715a3a91ff2ef85799e65ec" ;;
  linux-arm64)  SHA="ba28bd7e492c1e7b5b634c34468dfd14cf38800dc8a6910a2c4bca304040395f" ;;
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
