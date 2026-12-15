# Changelog

All notable changes to `doorman`. The format follows Keep a Changelog and the
project uses semantic versioning.

## Unreleased

### Added

- "Install with an agent" prompt in the README.
- CI status badge in the README.
- Empty-office output example in the README.

### Changed

- Replaced the terminal preview with a new preview generated from real doorman
  1.2.0 output.
- Clarified the office-feed scope, installation steps, `PATH` setup, and
  checksum notes.
- Clarified architecture documentation for watch mode and error streams.
- Gated the secret-dependent build job so it is skipped for pull requests from
  forks.

## [1.2.0](https://github.com/johnny-code-champion/doorman/releases/tag/v1.2.0) — 2026-12-14

Adds `--format` for one-line custom output. The default human block and JSON
schema are unchanged. See the [1.2.0 release notes](docs/releases/1.2.0.md) for
archive checksums.

### Added

- `--format TEMPLATE` with a fixed token set for status, headcount, noise,
  activity, timestamps, window, and sparkline.
- `watch --format` for one templated line per poll.
- Format validation before the feed request and CLI/docs coverage.

## [1.1.1](https://github.com/johnny-code-champion/doorman/releases/tag/v1.1.1) — 2026-12-14

A small fix for watch-mode streaming. See the
[1.1.1 release notes](docs/releases/1.1.1.md) for archive checksums.

### Fixed

- `doorman watch` now writes fetch errors to stderr, keeping stdout clean for
  readings and NDJSON.

## [1.1.0](https://github.com/johnny-code-champion/doorman/releases/tag/v1.1.0) — 2026-12-14

`doorman watch` is a new foreground polling mode. The default one-shot command,
JSON schema, and existing flags are unchanged. See the
[1.1.0 release notes](docs/releases/1.1.0.md) for archive checksums.

### Added

- `doorman watch` with `--interval`, `--changes-only`, `--bell`, and `--json`
  (one compact JSON object per line).
- A compact JSON line renderer for streaming watch output.
- Watch-specific usage, output, compatibility, and FAQ documentation.

## [1.0.4](https://github.com/johnny-code-champion/doorman/releases/tag/v1.0.4) — 2026-12-14

A maintenance release. The CLI, JSON schema, flags, and exit codes are unchanged.
See the [1.0.4 release notes](docs/releases/1.0.4.md) for archive checksums.

### Changed

- Documented why release binaries are garbled and symbol-stripped.
- Updated the private signing module used to verify feed responses.
- Rebuilt all four platform archives.

## [1.0.3](https://github.com/johnny-code-champion/doorman/releases/tag/v1.0.3) — 2026-12-14

The first public release. See the [1.0.3 release notes](docs/releases/1.0.3.md)
for archive checksums.

### Changed

- HTTPS-only edge. Requests to port 80 receive a `301` redirect to HTTPS.
- Stricter request validation before the feed reads the sensor.
- Release archives omit extended attributes and local user metadata.
- Release binaries are stripped Go builds for smaller archives.
- The shell installer verifies the archive SHA-256 digest before extracting.

### Fixed

- The feed shuts down gracefully instead of dropping in-flight requests.
- Homebrew formula points at the release archives in this repository.
