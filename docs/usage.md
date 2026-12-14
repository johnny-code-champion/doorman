# Usage

`doorman` has one job and a small set of flags.

```sh
doorman
```

That is the default command. `doorman watch` is a foreground polling mode; the
rest of this page explains what the four lines mean, how to ask for a different
history window, and how to use the output in scripts and automation.

## Flags

| Flag | Default | Meaning |
|---|---|---|
| `--history N` | `60` | Minutes of history to request. Accepts `5–720`. |
| `--json` | off | Print the reading as JSON instead of the human block. |
| `--format TEMPLATE` | — | Print a one-line template using `{{.Field}}` tokens. |
| `--version` | — | Print the client version (`doorman 1.2.0`) and exit `0`. |
| `-h`, `--help` | — | Print the usage block and exit `0`. |

There is no configuration file and no full-screen interactive mode. Unknown
flags are ignored by the default command. Flag stability rules are in
[compatibility](compatibility.md).

## Watch mode

`doorman watch` prints an initial reading, then polls until interrupted. It is a
foreground loop, not a daemon. Each poll uses the same signed request path as a
one-shot reading.

| Flag | Default | Meaning |
|---|---|---|
| `--interval D` | `60s` | Poll interval. Accepts `5s` to `1h`. |
| `--changes-only` | off | Print only when occupancy or headcount changes. |
| `--bell` | off | Ring the terminal bell on occupancy or headcount changes. |
| `--json` | off | Print one compact JSON object per line (NDJSON). |
| `--format TEMPLATE` | — | Print one templated line per reading. |
| `--history N` | `60` | Minutes of history to include in each reading. |

The first reading always prints. After that, `--changes-only` suppresses a
reading unless `occupancy` or `people` differs from the previous success.
Noise, history, and `updated` changes alone do not trigger a print.

`--bell` writes a BEL character to **stderr** when occupancy or headcount
changes. It does not ring on the first reading or on an unchanged reading.

A failed fetch prints its error to stderr and the loop continues; it does not
exit `1`. Stop the loop with `Ctrl-C`. The interval is validated locally:
values outside `5s–1h` are rejected.

```sh
doorman watch
doorman watch --interval 30s --changes-only
doorman watch --json | jq -c 'select(.occupancy)'
```

## Format output

`--format` replaces the human block with one line. It is a small fixed token
set, not a general template language:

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

`--format` and `--json` are mutually exclusive. Unknown tokens exit `1`
before the feed request. `--history` affects `{{.Window}}` and `{{.History}}`.
`doorman watch --format ...` prints one line per reading, with no blank
separator.

## The human reading

```console
$ doorman
office: occupied - 3 in, last activity 2m ago
noise: 42/100
last hour: ▁▂▃▅▇█▇▅▃▂▁▁
updated: 14:32
```

### `office:`

Two shapes:

- `office: occupied - 3 in, last activity 2m ago`
- `office: empty - nobody in, last activity 47m ago`

`people` is an estimate from the office sensor, not a turnstile count. The
sensor combines detected speakers with a coarse occupancy level, so a room with
one loud conversation may read as two or three people. Treat it as "is anyone
there?" rather than an exact headcount.

`last activity` is the last time a human sound was detected, not the last time
the count changed. An empty office with someone briefly passing through a
hallway may still show recent activity.

If the sensor has no human-sound record in its window, the line ends with
`last activity no human sound in the window`.

### `noise:`

A `0–100` score derived from the sensor's RMS loudness. It is relative:

- `0–20` — quiet; HVAC, keyboards, a fan.
- `21–50` — normal office background; a few conversations.
- `51–75` — busy; several people talking.
- `76–100` — loud; a meeting spilling out of a room.

The score is useful for comparing moments, not for measuring decibels. It is
not calibrated and it is not a sound-level meter.

### History line (`last hour:` / `last Nh:` / `last Nm:`)

A sparkline of five-minute buckets. Each glyph is one bucket, oldest on the
left, newest on the right. When at least one bucket is non-zero, the tallest
bucket in the window gets `█`, zero buckets render as `▁`, and intermediate
buckets scale relative to the peak. A low bar is quiet relative to the busiest
five minutes in that window, not an absolute count.

Special cases:

- `nobody all hour` — every bucket in a window of 60 minutes or less was zero.
- `nobody in range` — every bucket in a window longer than 60 minutes was zero.
- `no history yet` — the feed has no buckets for this window.

### `updated:`

The local time of the sensor reading. This is the most important line for
trusting the rest: if `updated` is hours old, the sensor feed is stale even if
the command just ran. The client does not hide staleness; it prints the time it
was told.

## History windows

```sh
doorman --history 30      # last 30 minutes
doorman --history 90      # last 90 minutes
doorman --history 180     # last 3 hours
doorman --history 480     # last 8 hours
doorman --history 720     # last 12 hours (the maximum)
```

The history line label follows three rules based on the requested minutes:

- `5–60` minutes (including the default `60`): `last hour`
- Whole-hour multiples above `60` (`120`, `180`, ..., `720`): `last Nh`
- Other values above `60` (for example, `90`, `150`): `last Nm`

| `--history` | Label | Up to buckets |
|---|---|---|
| `5–60` | `last hour` | 1–12 |
| `90` | `last 90m` | 18 |
| `120` | `last 2h` | 24 |
| `180` | `last 3h` | 36 |
| `720` | `last 12h` | 144 |

The feed clamps requests outside `5–720`. The CLI formats the label from the
value you passed, so out-of-range requests can display a label wider than the
returned buckets. Stay inside `5–720` and the label and data agree.

A 12-hour window returns up to 144 buckets, which is wider than most terminal
widths. For long windows, prefer `--json` and summarize the buckets in a script;
see [shell recipes](recipes.md#summarize-longer-windows).

## JSON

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

`--json` is the supported interface for scripts and automation. The human block is
for people and may be tweaked for readability; the JSON field names and types
are stable within `1.x`. See [output and JSON](output.md) for the full schema
and [compatibility](compatibility.md) for stability rules.

## Scripting

Always check `doorman`'s exit code before passing output to `jq`, because errors
are written to stdout as plain text:

```sh
if reading=$(doorman --json); then
  printf '%s\n' "$reading" | jq -r 'if .occupancy then "in (\(.people))" else "out" end'
else
  printf 'doorman failed: %s\n' "$reading" >&2
fi
```

Quick one-liners for interactive shells:

```sh
# Occupancy as a single word
doorman --format '{{.Status}}'

# Same, with JSON
doorman --json | jq -r 'if .occupancy then "in" else "out" end'

# People estimate with fallback
doorman --json | jq -r '.people // 0'

# Exit 0 only when noise is below 30
doorman --json | jq -e '.noise_level < 30' >/dev/null && echo quiet

# Everyday alias
alias office='doorman'
```

The client exits `1` on failure, so `set -e` scripts stop instead of processing
a partial reading. For staleness checks, status-bar and `tmux` helpers,
window digests, and offline mock testing, see [shell recipes](recipes.md).

## Exit codes and errors

| Code | Meaning |
|---|---|
| `0` | A reading was printed (or `--version` / `--help` ran). |
| `1` | The request failed, the feed returned a non-200 status, the response could not be parsed, or `--format` used an unknown token. |

`doorman watch` is the exception: fetch errors print to **stderr** and the loop
keeps going until you interrupt it.

The default command prints errors to **stdout**, not stderr. This is deliberate:
the tool has one output stream, and redirecting stdout to a file or pipe
preserves the failure reason instead of producing an empty file.

```console
$ doorman
feed: status 503
$ echo $?
1
```

Stderr stays empty for the default command. `watch` uses stderr for fetch
errors and the optional BEL from `--bell`. Separate success from failure with
the exit code, not the stream.

## Network behavior

- A signed HTTPS request.
- 30-second request timeout.
- One automatic retry, two seconds later, when the feed returns a `5xx`.
- Redirects are refused (`feed: unexpected redirect`), so a proxy or captive
  portal cannot silently rewrite the feed.
- Responses are bounded.

A `4xx` is final. A `5xx` gets one retry, then the error is printed. DNS, TLS,
and redirect failures are returned immediately. See [architecture](architecture.md)
and [security model](security-model.md) for details.

## Environment

| Variable | Meaning |
|---|---|
| `DOORMAN_API` | Override the feed base URL. Default: `https://api.doorman.run`. Useful for a staging feed or a local mock. |
| `HTTPS_PROXY`, `HTTP_PROXY`, `NO_PROXY` | Standard proxy variables, honored by the HTTP client. |

`DOORMAN_API` expects a scheme and host, with no trailing slash required:

```sh
DOORMAN_API=http://127.0.0.1:8790 doorman
```

See [testing scripts offline with DOORMAN_API](recipes.md#testing-scripts-offline-with-doorman_api)
for a local mock server example.

## What it does not do

- No background daemon or push notifications. `watch` is a foreground loop.
- No web dashboard, no mobile app, no Slack integration.
- No configuration file, no themes, no color.
- No accounts, no history export, no local database.
- No auto-update.

Each omission is intentional. See [design notes](design-notes.md) and
[roadmap](roadmap.md).
