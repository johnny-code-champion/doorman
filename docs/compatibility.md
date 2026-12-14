# Compatibility and versioning

This page defines what `doorman` promises to keep stable, what may change, and
which platforms are supported.

## Versioning

`doorman` follows semantic versioning (`MAJOR.MINOR.PATCH`). The current release
is **1.2.0**.

| Increment | What it contains |
|---|---|
| Patch (`1.0.x`) | Bug fixes, hardening, packaging fixes. No breaking changes. |
| Minor (`1.x.0`) | Backward-compatible additions: new optional flags or additive JSON fields. |
| Major (`2.0.0`) | Breaking changes to flags, exit codes, streams, or existing JSON fields. |

There is one release channel (`1.x`). There is no beta, nightly, or canary
track, and the CLI does not check for updates or auto-update.

## JSON output (`--json`)

The `--json` output is the stable contract for scripts and automation. Within `1.x`:

- **Existing keys and types stay fixed.** `occupancy` (boolean), `people`
  (integer), `last_activity` (string), `noise_level` (integer), `updated`
  (string), and `history` (array or `null`) keep their names and types.
- **History bucket keys stay fixed.** Each item in `history` keeps `t` (`HH:MM`
  string) and `count` (integer peak speakers in that five-minute bucket),
  ordered oldest first.
- **New fields are additive.** Future `1.x` releases may add top-level or
  per-bucket keys. Parsers must ignore unknown fields.
- **Handle empty history defensively.** `history` may be `null` or `[]` when no
  buckets exist. Treat both as "no history yet."
- **Treat `last_activity` as display text.** Current shapes include `just now`,
  `7m ago`, `2h ago`, `3d ago`, and `no human sound in the window`. New phrasing
  may appear; use `updated` and `history` when you need exact timestamps.
- **Parse `updated` as full RFC 3339.** The timestamp may end in `Z` (UTC) or
  carry a local offset (such as `-08:00`).

See [output and JSON](output.md) for the complete schema and examples.

## Human output

The default four-line block (`office:`, `noise:`, history, `updated:`) is
designed for humans, not parsers.

Within `1.x`, wording, spacing, or long-window sparkline rendering may change
for readability. What stays consistent:

- Four lines in fixed order: office, noise, history, updated.
- Plain text only: no color and no ANSI escape sequences.
- No spinner and no interactive prompts.
- `updated` is always shown so stale readings remain visible.

If a script depends on the reading, use `--json`.

## Flags, exit codes, and streams

Within `1.x`:

- Existing flags keep their names and behavior:
  - `--history N` (`5–720`, default `60`).
  - `--json`.
  - `--version`.
  - `-h`, `--help`.
- History label rules stay consistent: `last hour` for `5–60` minutes, `last Nh`
  for whole-hour windows above 60 (`120`–`720`), and `last Nm` for other windows
  above 60 (such as `90`).
- Unknown flags are ignored by the default command; `doorman watch` rejects
  unknown flags.
- Exit codes remain `0` on success (including `--version` and `--help`) and `1`
  on failure for the default command. `doorman watch` keeps running after a
  fetch error until interrupted.
- The default command writes readings and errors to **stdout**; **stderr**
  stays empty. `doorman watch` writes readings to stdout and fetch errors plus
  the optional BEL from `--bell` to stderr. Scripts must branch on exit code,
  not on stderr.
- `doorman watch` and its flags (`--interval`, `--changes-only`, `--bell`,
  `--json`, `--format`, `--history`) are additive within `1.x`; their names and
  meanings stay stable.
- `--format` token names (`Status`, `People`, `Noise`, `LastActivity`,
  `Updated`, `Timestamp`, `Window`, `History`) and their meanings stay stable
  within `1.x`.
- Environment variables `DOORMAN_API`, `HTTPS_PROXY`, `HTTP_PROXY`, and
  `NO_PROXY` keep their meaning.

## Client and feed compatibility

The CLI binary and the hosted feed (`api.doorman.run`) are versioned and
deployed separately.

- The hosted feed remains backward compatible with supported `1.x` clients.
- You do not need to upgrade the CLI every time the feed is updated.
- `1.0.3` is the first public release. If an older build receives
  `feed: status 403` when your clock is accurate, upgrade to the latest `1.x`
  release.

## Platforms

| Platform | Architecture | Status | Notes |
|---|---|---|---|
| macOS 13 (Ventura)+ | `arm64` | Supported | Native Apple silicon binary; no Rosetta needed. |
| macOS 13 (Ventura)+ | `amd64` | Supported | Intel Macs. |
| Linux | `x86_64` (`amd64`) | Supported | Static binary; works on glibc and musl distributions. |
| Linux | `arm64` (`aarch64`) | Supported | Static binary; works on glibc and musl distributions. |
| Windows (WSL) | `x86_64`, `arm64` | Supported via WSL | Runs the Linux static binary unchanged. |
| Windows (native) | — | Not built | Candidate on the [roadmap](roadmap.md), not scheduled. |
| macOS < 13, 32-bit, BSD | — | Not built | Not supported. |

Every supported binary is a single static executable with no runtime, no cgo,
and no external shared-library dependencies. TLS root certificates are read from
the operating system trust store.

## Upgrades and downgrades

Because `doorman` needs no configuration file, no local database, and no
background service, upgrading is a direct binary replacement via Homebrew or
`install.sh` with no migration step.

Published checksums are tied to the archive. A rebuilt archive gets a new
checksum; a behavioral change gets a new version number. See [release process](release-process.md) for artifact
handling and [CHANGELOG.md](../CHANGELOG.md) for version history.

## Related

- [Output and JSON](output.md) — field-by-field JSON schema and exit codes.
- [Release process](release-process.md) — channels, archives, and checksums.
- [Design notes](design-notes.md) — why JSON is stable and human output is
  loose.
- [Installation](installation.md) — requirements, upgrades, and checksums.
- [SECURITY.md](../SECURITY.md) — supported versions for security fixes.
