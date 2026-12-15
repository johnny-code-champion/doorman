<p align="center">
  <img src="assets/icon.png" alt="doorman" width="88" />
</p>

# doorman

**Office occupancy from the terminal.**

Built and used by me, Adam Bellevue, for my office in London.

[![release](https://img.shields.io/github/v/release/johnny-code-champion/doorman?label=release)](https://github.com/johnny-code-champion/doorman/releases)
[![platforms](https://img.shields.io/badge/platforms-macOS%20%7C%20Linux-lightgrey)](docs/installation.md)
[![homebrew](https://img.shields.io/badge/homebrew-johnny--code--champion%2Ftap-orange)](https://github.com/johnny-code-champion/homebrew-tap)
[![validate](https://github.com/johnny-code-champion/doorman/actions/workflows/validate.yml/badge.svg?branch=main)](https://github.com/johnny-code-champion/doorman/actions/workflows/validate.yml)

`doorman` is a single-command CLI that prints one office-occupancy reading in
your terminal. A reading reports whether the office is occupied, an estimated
headcount, the time since the last detected human sound, a relative noise score,
a recent activity sparkline, and the sensor timestamp. Readings come from Adam
Bellevue's office sensor in London via `api.doorman.run`; `doorman` does not
connect to your own office or sensors. It is not an access-control,
employment-monitoring, or emergency system.

![Example doorman 1.2.0 output in a terminal](docs/images/terminal.png)

```console
$ doorman
office: occupied - 3 in, last activity 2m ago
noise: 42/100
last hour: ▁▂▃▅▇█▇▅▃▂▁▁
updated: 14:32
```

Contents: [Why it exists](#why-it-exists) · [Install](#install) ·
[Quickstart](#quickstart) · [Watch mode](#watch-mode) ·
[The reading](#the-reading) · [JSON and scripting](#json-and-scripting) ·
[How it works](#how-it-works) · [Privacy](#privacy) ·
[Requirements](#requirements) · [Documentation](#documentation) ·
[Versioning](#versioning) · [License](#license)

## Why it exists

Most office occupancy tools are built around web dashboards and weekly reports.
`doorman` is a personal tool. I built it for my own office in London and use it
every day. It answers a smaller question before I commute or walk over: is
anyone in the office right now?

A reading prints once the feed responds: four plain-text lines in a fixed order.
Plain output without colors or animations behaves identically in a local
terminal, over SSH, inside shell scripts, and inside pipelines.

`doorman` runs only when you invoke it. There is nothing to sign into, write a
configuration file for, or leave running in the background. The client sends no
analytics events.

## Install

### Homebrew

Homebrew is the recommended installation path on macOS and Linux:

```sh
brew trust johnny-code-champion/tap   # only if Homebrew asks
brew install johnny-code-champion/tap/doorman
```

Homebrew verifies the release archive checksum automatically from the tap
formula. Update later with `brew update && brew upgrade doorman`.

### Shell installer

To install without Homebrew, run the POSIX shell installer:

```sh
curl -fsSL https://raw.githubusercontent.com/johnny-code-champion/doorman/main/install.sh | sh
```

To inspect the script first:

```sh
curl -fsSL https://raw.githubusercontent.com/johnny-code-champion/doorman/main/install.sh -o install.sh
less install.sh
sh install.sh
```

[install.sh](install.sh) detects your OS and CPU architecture, downloads the
matching release archive from GitHub Releases, checks its SHA-256 digest against
the pinned value, and installs the binary to `~/.local/bin/doorman` in user
space. If `~/.local/bin` is missing from your `PATH`, add:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Published SHA-256 digests, manual verification steps, upgrade notes, and uninstall
commands are in [docs/installation.md](docs/installation.md).

### Install with an agent

To have a coding agent check the requirements and install it, paste this prompt:

```text
Set up doorman, Adam Bellevue's terminal occupancy check for his office in London, so I can check whether the office is occupied. Read https://github.com/johnny-code-champion/doorman and check that this machine meets the requirements in the install guide. If it is supported, follow the install guide and install release 1.2.0 from the published release rather than building from source, using Homebrew if available or the shell installer otherwise. Homebrew and the shell installer verify the release archive automatically; only if you download an archive manually, compare its SHA-256 against the published table before installing. Confirm `doorman --version` prints `doorman 1.2.0`, run one reading, and verify `doorman --format '{{.Status}}'` and `doorman --json` separately. If the environment is unsupported, tell me what is missing. Leave the installation and any added tap in place. Ask before changing my shell config for any reason, including PATH, aliases, or snippets, and show the exact edit first. Then ask how I want to use it — a one-off check, a watch loop, an alias, or a tmux/status-bar snippet — and how much history I want (default 60 minutes).
```

### Verify the install

```sh
doorman --version
doorman
```

`doorman --version` prints `doorman 1.2.0`.

## Quickstart

```sh
doorman                    # current reading with 60 minutes of history
doorman --history 180      # last 3 hours of five-minute buckets
doorman --json             # structured output for scripts and automation
doorman --format '{{.Status}}'  # one-line custom output
doorman watch              # refresh every 60 seconds until interrupted
doorman watch --changes-only  # only when occupancy or headcount changes
doorman --version          # print installed version
doorman --help             # print flag summary
```

### Flags

| Flag | Default | Description |
|---|---|---|
| `--history N` | `60` | Minutes of history to request (`5` to `720`). |
| `--json` | off | Print the reading as a JSON object. |
| `--format TEMPLATE` | — | Print a one-line template using `{{.Field}}` tokens. |
| `--version` | — | Print the CLI version and exit `0`. |
| `-h`, `--help` | — | Print usage information and exit `0`. |

### Watch mode

`doorman watch` prints an initial reading, then polls until interrupted. It is a
foreground loop, not a daemon, and reuses the same signed request path.

| Flag | Default | Description |
|---|---|---|
| `--interval D` | `60s` | Poll interval (`5s` to `1h`). |
| `--changes-only` | off | Print only when occupancy or headcount changes. |
| `--bell` | off | Ring the terminal bell on occupancy or headcount changes. |
| `--json` | off | Print one compact JSON object per line (NDJSON). |
| `--format TEMPLATE` | — | Print one templated line per reading. |

`--history`, `--version`, and `--help` also work with `watch`. `--changes-only`
compares occupancy and headcount; noise and history changes alone do not print.
Fetch errors print to stderr and the loop continues. Stderr is otherwise empty
except the optional BEL written by `--bell`.

### Format output

`--format` replaces the human block with one line. The supported tokens are:

| Token | Output |
|---|---|
| `{{.Status}}` | `in` or `out` |
| `{{.People}}` | Estimated headcount |
| `{{.Noise}}` | Noise score, `0–100` |
| `{{.LastActivity}}` | Feed's humanized last-activity string |
| `{{.Updated}}` | Sensor timestamp as local `HH:MM` |
| `{{.Timestamp}}` | Raw RFC 3339 sensor timestamp |
| `{{.Window}}` | History label, such as `last hour` |
| `{{.History}}` | Sparkline or empty-state text |

```sh
doorman --format '{{.Status}}'
doorman --format '{{.People}} in, noise {{.Noise}}'
doorman --format '{{.Status}} {{.Updated}}'
```

`--format` and `--json` are mutually exclusive. An unknown token exits `1`.
In watch mode, `--format` prints one line per reading, with no blank separator.

### Exit codes and output streams

| Exit code | Meaning |
|---|---|
| `0` | Reading printed successfully (or `--version` / `--help` completed). |
| `1` | Network failure, non-200 HTTP status, or malformed feed response. |

Errors print to **stdout** while **stderr** remains empty for the default
command. `doorman watch` writes fetch errors and the optional BEL from `--bell`
to **stderr**, keeping its stdout stream clean. Stop watch with `Ctrl-C`.

Branch on the exit status in scripts:

```sh
doorman; echo "exit: $?"
```

### Environment variables

| Variable | Default | Purpose |
|---|---|---|
| `DOORMAN_API` | `https://api.doorman.run` | Override the feed base URL for staging or a local mock. |
| `HTTPS_PROXY` | system default | Route outbound HTTPS requests through a proxy. |
| `NO_PROXY` | system default | Bypass the proxy for listed hosts. |

Full usage details and edge cases live in [docs/usage.md](docs/usage.md).

## The reading

An occupied reading and an empty reading share the same four-line layout:

```console
$ doorman
office: occupied - 3 in, last activity 2m ago
noise: 42/100
last hour: ▁▂▃▅▇█▇▅▃▂▁▁
updated: 14:32
```

```console
$ doorman
office: empty - nobody in, last activity 47m ago
noise: 11/100
last hour: nobody all hour
updated: 14:32
```

### Field breakdown

| Line | Description |
|---|---|
| `office:` | Shows `occupied - N in` or `empty - nobody in`, followed by `last activity` (the most recent detected human sound, or `no human sound in the window`). The count is a rough estimate from the office sensor. |
| `noise:` | Relative loudness score from `0` to `100` derived from the sensor RMS level. `0`–`20` is quiet background; `21`–`50` is normal office chatter; `51`–`75` is busy; `76`–`100` is loud. The scale is uncalibrated and meant for quick comparisons. |
| History | One Unicode block glyph per five-minute bucket from oldest (left) to newest (right). Bar heights scale to the busiest bucket in the requested window. |
| `updated:` | Local wall-clock time when the office sensor recorded the reading. Compare it with your clock to see whether the reading is fresh or stale. |

### History windows

`--history` accepts any value from `5` to `720` minutes (default `60`). The
hosted feed clamps out-of-range values while the CLI labels the window you asked
for.

| Request | Label | Buckets |
|---|---|---|
| `doorman` | `last hour:` | up to 12 |
| `doorman --history 90` | `last 90m:` | up to 18 |
| `doorman --history 120` | `last 2h:` | up to 24 |
| `doorman --history 180` | `last 3h:` | up to 36 |
| `doorman --history 720` | `last 12h:` | up to 144 |

Special history lines:

- `nobody all hour` appears when every bucket in a window of 60 minutes or less is zero.
- `nobody in range` appears when every bucket in a window longer than 60 minutes is zero.
- `no history yet` appears when the feed has no recorded buckets for the window.

Long windows such as `--history 720` produce up to 144 glyphs and can wrap in
narrow terminals. Pair longer windows with `--json` when summarizing a full day.

## JSON and scripting

Pass `--json` for structured output suited to scripts, status bars, and automation:

```sh
doorman --json
```

```json
{
  "occupancy": true,
  "people": 3,
  "last_activity": "2m ago",
  "noise_level": 42,
  "updated": "2026-12-14T14:32:07Z",
  "history": [
    { "t": "13:37", "count": 0 },
    { "t": "13:42", "count": 1 },
    { "t": "13:47", "count": 3 }
  ]
}
```

### Schema summary

| Field | Type | Notes |
|---|---|---|
| `occupancy` | boolean | `true` when at least one person is detected. |
| `people` | integer | Estimated count (`0` or higher). |
| `last_activity` | string | Humanized elapsed time (`just now`, `7m ago`, `2h ago`, `no human sound in the window`). |
| `noise_level` | integer | Relative loudness from `0` to `100`. |
| `updated` | string | RFC 3339 sensor timestamp (UTC or local offset). |
| `history` | array or `null` | Five-minute buckets (`{ "t": "HH:MM", "count": N }`), oldest first. |

Within `1.x`, existing JSON field names and types stay stable. New fields may be
added in minor releases; parsers should ignore unknown keys. See
[docs/output.md](docs/output.md) for the complete schema, edge cases, and error
strings.

### Scripting examples

Print `in` or `out`:

```sh
doorman --json | jq -r 'if .occupancy then "in" else "out" end'
```

Check whether the office is currently quiet:

```sh
doorman --json | jq -e '.noise_level < 30' >/dev/null && echo quiet
```

Find the highest five-minute count over the last three hours:

```sh
doorman --json --history 180 | jq '[.history[]?.count] | max // 0'
```

Add a short shell alias:

```sh
alias office=doorman
```

## How it works

```text
┌──────────────┐        HTTPS         ┌──────────────────┐        ┌──────────────┐
│ doorman CLI  │ ───────────────────> │  hosted feed     │ ─────> │ office       │
│ (static bin) │ <─────────────────── │  api.doorman.run │        │ sensor store │
└──────────────┘        JSON          └──────────────────┘        └──────────────┘
```

The CLI sends a signed HTTPS `POST` request to `api.doorman.run` and asks for
the current reading and five-minute history buckets for one office. The hosted
feed reads the office sensor store in read-only mode and returns JSON. The CLI
parses the response locally and prints either the four-line block or the JSON
document.

### Request behavior

- **Authentication model:** Single-tenant feed for one office. Requests carry a
  timestamp (valid within a ±120-second window) and a client signature to filter
  stray traffic.
- **Timeouts and retries:** Requests time out after 30 seconds. A 5xx response
  triggers one automatic retry after two seconds; 4xx, DNS, and TLS errors
  return immediately.
- **Safety limits:** Redirects are refused and response size is bounded.
- **Health check:** Test basic connectivity to the feed directly:

```sh
curl -sS https://api.doorman.run/api/v1/health
```

A healthy feed responds with `{"ok":true}`. More architectural detail is in
[docs/architecture.md](docs/architecture.md) and
[docs/design-notes.md](docs/design-notes.md).

### Why the release is garbled

The feed is small and single-tenant. A handful of copied clients polling every
few seconds is enough to be noticeable. The client carries a fixed
request-signing seed, so a plainly readable binary is an easy template: copy the
request, replay the signature, poll in a loop. Release builds are therefore
garbled and stripped of Go symbol names. This is a speed bump for casual bots,
not a security boundary — the seed still ships in the binary, and the feed
enforces its own limits. The goal is to keep a small office feed from becoming a
shared scraping endpoint.

## Privacy

- **Sent with the reading request:** The requested history window in minutes, a
  request timestamp, and a request signature over HTTPS.
- **Not sent by the reading request:** Names, emails, accounts, device
  identifiers, cookies, analytics events, or telemetry beacons.
- **Server logs:** The hosted feed retains short-lived operational logs
  (timestamp, HTTP status, latency, and error text) to debug failures.

Full details are in [docs/privacy.md](docs/privacy.md).

## Source

The CLI source is in this repository: `cmd/doorman`, `internal/reading`,
`internal/wire`, and `internal/version`.

See [source](docs/source.md) for the layout and build instructions.

## Requirements

| Platform | Architecture | Notes |
|---|---|---|
| macOS 13+ (Ventura or newer) | `arm64`, `amd64` | Native static binary for Apple silicon and Intel. |
| Linux | `x86_64`, `arm64` | Static binary; works on both glibc and musl distributions. |
| Windows | — | No native build. Runs via WSL using the Linux binary. |

- **Disk space:** About 5.5 MB for the static binary.
- **Network:** Outbound HTTPS to `api.doorman.run:443`.
- **Permissions:** Installs and runs entirely in user space. Inbound ports and
  elevated privileges are unnecessary.

## Documentation

### Guides

- [Installation](docs/installation.md) — Homebrew, shell installer, SHA-256
  verification, upgrades, proxies, and uninstall.
- [Usage](docs/usage.md) — flags, human reading details, history windows,
  scripting, and environment variables.
- [Output and JSON](docs/output.md) — complete JSON schema, exit codes, error
  strings, and `jq` recipes.
- [Shell recipes](docs/recipes.md) — exit-checked scripts, staleness checks,
  status-bar helpers, window digests, and offline mock testing.
- [Troubleshooting](docs/troubleshooting.md) — PATH issues, DNS, proxies, clock
  skew, TLS, and stale readings.

### Background

- [Architecture](docs/architecture.md) — components, request lifecycle, failure
  behavior, and security model.
- [Security model](docs/security-model.md) — trust boundaries, TLS, redirect
  refusal, request signing, and binary verification.
- [Compatibility and versioning](docs/compatibility.md) — 1.x JSON and flag
  stability, human output policy, and supported platforms.
- [Design notes](docs/design-notes.md) — tradeoffs behind the four-line output
  and intentional omissions.
- [Privacy](docs/privacy.md) — data sent per request, retention, and logs.
- [FAQ](docs/faq.md) — short answers to common questions.
- [Roadmap](docs/roadmap.md) — near-term work and explicit non-goals.

### Project and releases

- [Release 1.2.0](docs/releases/1.2.0.md) — current release summary and
  archive checksums.
- [Release 1.1.1](docs/releases/1.1.1.md) — watch stream fix.
- [Release 1.1.0](docs/releases/1.1.0.md) — watch mode.
- [Release 1.0.4](docs/releases/1.0.4.md) — maintenance release.
- [Release 1.0.3](docs/releases/1.0.3.md) — first public release.
- [Release process](docs/release-process.md) — single release channel, archive
  layout, checksum chain, and client/feed cadence.
- [Changelog](CHANGELOG.md) — version history.
- [Contributing](CONTRIBUTING.md) — documentation, installer, and bug
  report guidelines.
- [Support](SUPPORT.md) — where to ask questions and report issues.
- [Security](SECURITY.md) — supported versions, vulnerability reporting, and
  download verification.
- [Terms](TERMS.md) — binary and hosted feed usage terms.
- [Third-party notices](THIRD_PARTY_NOTICES.md) — bundled runtime notices.

## Versioning

`1.x` is the stable release line and follows semantic versioning. Flags and JSON
fields are additive within minor releases; breaking changes wait for `2.0`.

There is one release channel and the CLI never checks for updates in the
background. Upgrade through Homebrew (`brew update && brew upgrade doorman`) or
by rerunning [install.sh](install.sh). The hosted feed is versioned separately
and remains compatible with `1.x` clients.

Current release: **1.2.0** ([release notes](docs/releases/1.2.0.md) ·
[changelog](CHANGELOG.md)).

## Author

Built and maintained by Adam Bellevue.

## License

The `doorman` binary is free for personal and commercial use. Documentation in
this repository is licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

See [LICENSE](LICENSE), [TERMS.md](TERMS.md), and
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for full terms.
