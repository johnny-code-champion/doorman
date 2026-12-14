# Shell recipes

Practical shell patterns for `doorman`. Every example uses `--json`, which is
the stable interface for scripts; see [output and JSON](output.md) for the
schema and [compatibility](compatibility.md) for versioning guarantees.

## Before you script

Two client behaviors matter in every shell snippet:

1. **Errors go to stdout.** Stderr stays empty. If a request fails, piping
   `doorman --json` straight into `jq` feeds plain error text into `jq`.
2. **Exit code is the signal.** `0` means a valid reading was printed; `1` means
   the request or parse failed.

Save stdout first and branch on the exit code:

```sh
if ! reading=$(doorman --json); then
  printf 'doorman failed: %s\n' "$reading" >&2
  exit 1
fi
```

All scripts below follow this pattern when handling failures.

## Aliases and everyday helpers

Short alias for the default reading:

```sh
alias office='doorman'
```

Quick view of the workday so far (eight hours):

```sh
alias office-day='doorman --history 480'
```

Compact one-line summary for interactive use:

```sh
doorman --format '{{.Status}} (~{{.People}}) | noise {{.Noise}}/100 | last {{.LastActivity}} | updated {{.Updated}}'
```

For custom logic, wrap `--json`:

```sh
office-line() {
  local reading
  if ! reading=$(doorman --json); then
    printf 'office: unavailable (%s)\n' "$reading" >&2
    return 1
  fi
  printf '%s\n' "$reading" | jq -r '
    if .occupancy then
      "in (~\(.people)) | noise \(.noise_level)/100 | last \(.last_activity) | updated \(.updated)"
    else
      "empty | noise \(.noise_level)/100 | last \(.last_activity) | updated \(.updated)"
    end
  '
}
```

## Conditional checks

Exit `0` only when at least one person is detected:

```sh
reading=$(doorman --json) && printf '%s\n' "$reading" | jq -e '.occupancy == true' >/dev/null
```

Check whether the office is occupied and reasonably quiet (`noise_level < 30`):

```sh
if reading=$(doorman --json); then
  if printf '%s\n' "$reading" | jq -e '.occupancy and (.noise_level < 30)' >/dev/null; then
    echo "people are in and it is quiet"
  fi
fi
```

Quick "should I head in?" helper:

```sh
head-in() {
  local reading
  if ! reading=$(doorman --json); then
    printf 'Could not check the office: %s\n' "$reading" >&2
    return 1
  fi
  printf '%s\n' "$reading" | jq -r '
    if .occupancy and .noise_level >= 75 then
      "Occupied (~\(.people)), loud right now (\(.noise_level)/100)."
    elif .occupancy then
      "Occupied (~\(.people)), noise \(.noise_level)/100, last activity \(.last_activity)."
    else
      "Empty right now. Last activity: \(.last_activity)."
    end
  '
}
```

## Check for stale readings

`updated` is the sensor's RFC 3339 timestamp, not the time you ran `doorman`. If
the sensor stops reporting, `doorman` still exits `0` and prints the last
reading it received.

When `updated` is UTC (ending in `Z`), `jq` can compute its age directly:

```sh
if reading=$(doorman --json); then
  printf '%s\n' "$reading" | jq -r '
    (now - (.updated | fromdateiso8601) | floor) as $age |
    if $age > 900 then
      "stale (\($age / 60 | floor)m old)"
    else
      "fresh (\($age)s old)"
    end
  '
fi
```

Because `updated` may carry a local offset such as `-08:00`, and `jq`'s
`fromdateiso8601` only parses UTC (`Z`) timestamps, use Python 3.11+ when you
want offset-safe parsing:

```sh
if reading=$(doorman --json); then
  printf '%s\n' "$reading" | python3 -c '
import json, sys
from datetime import datetime, timezone

data = json.load(sys.stdin)
updated = data["updated"]
ts = datetime.fromisoformat(updated)
age = int((datetime.now(timezone.utc) - ts.astimezone(timezone.utc)).total_seconds())
state = "stale" if age > 900 else "fresh"
print(f"{state} ({age // 60}m old) - updated {updated}")
'
fi
```

## Summarize longer windows

For windows longer than an hour, `--history` returns up to 144 five-minute
buckets (`--history 720`). A 144-character sparkline wraps in most terminals, so
use `--json` and summarize the buckets instead.

Every example uses `.history // []` so a `null` history is handled cleanly.

### Peak bucket and time

Find the busiest five-minute bucket in the last eight hours:

```sh
if reading=$(doorman --json --history 480); then
  printf '%s\n' "$reading" | jq -r '
    (.history // []) as $h |
    if ($h | length) == 0 then
      "no history yet"
    else
      ($h | max_by(.count)) as $peak |
      if $peak.count == 0 then
        "nobody in range"
      else
        "peak ~\($peak.count) at \($peak.t)"
      end
    end
  '
fi
```

### Approximate active time

Count buckets with at least one speaker detected and convert to approximate
minutes (each bucket is five minutes):

```sh
if reading=$(doorman --json --history 480); then
  printf '%s\n' "$reading" | jq -r '
    [(.history // [])[] | select(.count > 0)] | length as $n |
    "\($n) active buckets (~\($n * 5) minutes)"
  '
fi
```

### Longest quiet stretch

Find the longest consecutive run of empty (`count == 0`) buckets in a 12-hour
window:

```sh
if reading=$(doorman --json --history 720); then
  printf '%s\n' "$reading" | python3 -c '
import json, sys

history = json.load(sys.stdin).get("history") or []
best_start = best_end = None
best_len = cur_len = 0
cur_start = None

for b in history:
    if b["count"] == 0:
        if cur_len == 0:
            cur_start = b["t"]
        cur_len += 1
        if cur_len > best_len:
            best_len, best_start, best_end = cur_len, cur_start, b["t"]
    else:
        cur_len = 0

if best_len == 0:
    print("no empty buckets in range")
else:
    print(f"longest quiet stretch: {best_start}-{best_end} ({best_len * 5}m)")
'
fi
```

### Export buckets to TSV or CSV

Tab-separated output for quick terminal inspection or `awk`:

```sh
if reading=$(doorman --json --history 180); then
  printf '%s\n' "$reading" | jq -r '
    ["time", "count"],
    ((.history // [])[] | [.t, .count])
    | @tsv
  '
fi
```

Replace `@tsv` with `@csv` for comma-separated output.

## Status bars and shell prompts

Do not run `doorman` directly on every shell prompt. Every invocation makes
an HTTPS request, which slows down your prompt and sends unnecessary traffic to
the feed.

Keep the reading in your own wrapper with a short TTL (for example, 120
seconds) instead. This helper writes a temporary file under `${TMPDIR:-/tmp}`
and only refreshes it when it is missing or older than two minutes:

```sh
#!/bin/sh
# Save as ~/.local/bin/doorman-status and chmod +x.
set -eu

STATUS="${TMPDIR:-/tmp}/doorman-status.json"
TTL=120

refresh=1
if [ -f "$STATUS" ]; then
  now=$(date +%s)
  if mtime=$(stat -f %m "$STATUS" 2>/dev/null); then
    :
  else
    mtime=$(stat -c %Y "$STATUS")
  fi
  if [ $((now - mtime)) -lt "$TTL" ]; then
    refresh=0
  fi
fi

if [ "$refresh" -eq 1 ]; then
  tmp="${STATUS}.tmp.$$"
  if doorman --json > "$tmp"; then
    mv "$tmp" "$STATUS"
  else
    rm -f "$tmp"
  fi
fi

if [ -f "$STATUS" ]; then
  jq -r 'if .occupancy then "office:\(.people)" else "office:0" end' "$STATUS"
else
  printf 'office:?\n'
fi
```

### tmux status bar

Point `tmux` at the status helper in `~/.tmux.conf`:

```tmux
set -g status-interval 60
set -g status-right '#(~/.local/bin/doorman-status) | %H:%M'
```

## Periodic logging

If you want a personal log of readings across the week, append compact JSON
lines from `cron` every 15 minutes. Check the exit code before appending so a
transient error string never corrupts the log:

```sh
#!/bin/sh
set -eu

LOG="${HOME}/office-readings.jsonl"
if reading=$(doorman --json --history 15); then
  printf '%s\n' "$reading" | jq -c '.' >> "$LOG"
fi
```

Keep scheduled intervals reasonable (15 minutes or longer). For live monitoring,
use `doorman watch` instead of a tight cron loop.

## Testing scripts offline with `DOORMAN_API`

You can test scripts and error handling without calling the live feed by running
a local mock server and pointing `DOORMAN_API` at it.

Save this mock server and run it in one terminal:

```sh
python3 - <<'PY'
import json
from http.server import BaseHTTPRequestHandler, HTTPServer

FIXTURE = {
    "occupancy": True,
    "people": 2,
    "last_activity": "3m ago",
    "noise_level": 38,
    "updated": "2026-12-14T14:32:07Z",
    "history": [
        {"t": "13:37", "count": 0},
        {"t": "13:42", "count": 1},
        {"t": "13:47", "count": 2},
    ],
}

class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        if length:
            self.rfile.read(length)
        body = json.dumps(FIXTURE).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

HTTPServer(("127.0.0.1", 8790), Handler).serve_forever()
PY
```

Then run `doorman` against the mock in another terminal:

```sh
DOORMAN_API=http://127.0.0.1:8790 doorman
DOORMAN_API=http://127.0.0.1:8790 doorman --json
```

To test failure paths, change `send_response(200)` to `503` (the CLI retries
once after two seconds and exits `1`) or `302` with a `Location` header (the CLI
refuses the redirect and prints `feed: unexpected redirect`).

## Related

- [Usage](usage.md) — flags, history windows, and environment variables.
- [Output and JSON](output.md) — full schema, exit codes, and error strings.
- [Compatibility](compatibility.md) — stability guarantees for `1.x` scripts.
- [Troubleshooting](troubleshooting.md) — diagnosing network, proxy, and clock
  issues.
