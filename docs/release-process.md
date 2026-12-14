# Release process

How `doorman` releases are versioned, packaged, verified, and delivered.

## Single channel, no auto-update

`doorman` has one release channel: the `1.x` stable line. There are no nightly,
beta, or canary builds.

The binary never phones home to check for updates and never updates itself in
the background. Upgrades happen only when you run Homebrew (`brew upgrade
doorman`) or re-run `install.sh`.

Releases are cut when there is a meaningful bug fix, security or hardening
improvement, or backward-compatible addition — not on a fixed calendar cadence.

## Versioning and tags

Releases use semantic versioning (`X.Y.Z`) and are tagged on GitHub as `vX.Y.Z`
(for example, `v1.2.0`). See [compatibility](compatibility.md) for what each
version increment means.

## Release archives

Each release publishes four static platform archives on the
[GitHub releases page](https://github.com/johnny-code-champion/doorman/releases):

| Platform | Archive name | Binary inside |
|---|---|---|
| macOS Apple silicon | `doorman-vX.Y.Z-darwin-arm64.tar.gz` | `doorman-darwin-arm64` |
| macOS Intel | `doorman-vX.Y.Z-darwin-amd64.tar.gz` | `doorman-darwin-amd64` |
| Linux x86_64 | `doorman-vX.Y.Z-linux-amd64.tar.gz` | `doorman-linux-amd64` |
| Linux arm64 | `doorman-vX.Y.Z-linux-arm64.tar.gz` | `doorman-linux-arm64` |

Packaging properties:

- Each archive contains exactly one executable binary and nothing else.
- Archives are built cleanly with no macOS extended attributes and no local
  user metadata.
- Binaries are static with no runtime or shared-library dependencies.

## Checksum chain

Published archives are pinned by SHA-256. A rebuilt archive gets a new checksum;
the release notes, installation table, installer, and tap formula are updated
together. After announcement, a behavioral rebuild gets a new version number.

Every release updates four verification points with the same
SHA-256 digests:

1. **Release notes** — on GitHub Releases and in `docs/releases/<version>.md`
   (current: [1.2.0](releases/1.2.0.md)).
2. **Installation guide** — the verification table in
   [installation](installation.md#verify-a-download).
3. **Homebrew formula** — in `johnny-code-champion/tap`, verified automatically
   by `brew install` and `brew upgrade`.
4. **Manual installer** — hardcoded per-platform SHA-256 values in `install.sh`,
   verified before unpacking.

If any download's computed SHA-256 does not match the recorded digest, both
Homebrew and `install.sh` abort before installing the binary.

## How a release rolls out

1. The four platform archives are published to GitHub Releases under `vX.Y.Z`
   with their SHA-256 checksums.
2. [CHANGELOG.md](../CHANGELOG.md), `docs/releases/X.Y.Z.md`,
   [docs/installation.md](installation.md), and `install.sh` are updated to the
   new version and digests.
3. The Homebrew formula in `johnny-code-champion/tap` is updated to point at the
   new release archives and checksums.

Because Homebrew stores tap metadata locally, run `brew update` before
`brew upgrade doorman` so Homebrew picks up the latest formula.

## Client releases vs. feed deployments

The CLI and the hosted feed (`api.doorman.run`) are released independently.

- Feed deployments stay backward compatible with supported `1.x` clients.
- The feed shuts down gracefully during updates rather than dropping in-flight
  requests.
- Feed-side changes that affect user-visible behavior (such as the HTTPS-only
  port 80 redirect shipped alongside `1.0.3`) are recorded in
  [CHANGELOG.md](../CHANGELOG.md).

## Current release

| Version | Status | Notes |
|---|---|---|
| `1.2.0` | Current release | See [1.2.0 release notes](releases/1.2.0.md). |

Supported release lines for security updates are listed in
[SECURITY.md](../SECURITY.md).

## Related

- [Installation](installation.md) — install paths, checksum verification, and
  upgrades.
- [Compatibility](compatibility.md) — semantic versioning and stability
  contracts.
- [Security model](security-model.md) — binary integrity and verification
  boundaries.
- [1.2.0 release notes](releases/1.2.0.md) — notes and checksums for the
  current release.
- [CHANGELOG.md](../CHANGELOG.md) — full change history.
