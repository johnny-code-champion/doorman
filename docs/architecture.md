# Architecture

`doorman` is a thin client in front of a small, single-tenant feed. There is no
local server, no database, and no background process. This page describes the
components, request lifecycle, failure behavior, and trust boundaries.

## The shape

```text
┌──────────────┐        HTTPS         ┌──────────────────┐        ┌──────────────┐
│ doorman CLI  │ ───────────────────> │  hosted feed     │ ─────> │ office       │
│ (static bin) │ <─────────────────── │  api.doorman.run │        │ sensor store │
└──────────────┘        JSON          └──────────────────┘        └──────────────┘
```

The CLI formats the reading locally. The feed validates requests, queries the
sensor store, and returns the reading and history buckets. The sensor store is
read-only from the feed's point of view.

## Components

### CLI

- A static Go binary built for macOS 13+ (`arm64`, `amd64`) and Linux
  (`x86_64`, `arm64`).
- No runtime dependencies, no cgo, and no external shared libraries.
- No configuration file is required. The documented environment inputs are
  `DOORMAN_API` (feed base URL override) and standard proxy variables
  (`HTTPS_PROXY`, `HTTP_PROXY`, `NO_PROXY`).
- Requests are signed. No daemon or scheduler. `doorman watch` is a
  foreground client-side loop that reuses the same request path.
- Formats both the four-line human block and `--json` locally from the feed's
  JSON response.

### Edge

- TLS termination and HTTP/2 at the Cloudflare edge on port 443.
- Requests to port 80 receive a `301` redirect to HTTPS. The CLI connects
  directly over HTTPS and never initiates plain HTTP to the hosted feed.
- The origin connects out through a tunnel and does not accept direct inbound
  connections from the public internet.
- The edge returns the feed's JSON unchanged.

### Feed

- A small service serving one office.
- Checks the timestamp window (±120 seconds) and request signature before
  reading the sensor.
- Opens the sensor store in read-only mode.
- Builds the reading: `occupancy`, `people`, `last_activity`, `noise_level`,
  `updated`, and five-minute `history` buckets (`t`, `count`).
- Returns JSON on success and plain HTTP status codes with short bodies on
  error.
- Shuts down gracefully during deployments instead of dropping in-flight
  requests.

### Sensor store

- The office occupancy and noise sensor writes a live status row and rolling
  five-minute activity buckets.
- The feed only reads; it never writes to the sensor store.
- If the sensor stops updating, the feed continues serving the last recorded
  row, and `updated` exposes the staleness.

## Request lifecycle

1. The CLI resolves `api.doorman.run` (or the host in `DOORMAN_API`).
2. It opens TLS using the operating system trust store and sends a `POST` to
   `/api/v1/presence?history_minutes=N` with a 30-second timeout. `POST` keeps
   proxies from caching a live reading.
3. The request carries a UTC timestamp and an Ed25519 signature. This is a
   traffic filter, not user authentication.
4. The edge forwards the request to the origin through the tunnel.
5. The feed validates the timestamp window and signature, reads the sensor
   store, and returns JSON.
6. The CLI refuses any HTTP redirect, bounds the response, parses the JSON, and
   prints either the four-line block or the JSON object to stdout with exit
   code `0`.
7. If the feed returns a `5xx`, the CLI waits two seconds and retries once. For
   the default one-shot command, any other failure (`4xx`, DNS, TLS, redirect,
   timeout, or invalid JSON) is final and exits `1`, writing the error to
   stdout while keeping stderr empty. `doorman watch` instead writes fetch
   errors and the optional BEL from `--bell` to stderr and keeps polling.

## Request envelope

The client sends these request headers; the application-level pieces are:

| Piece | Value |
|---|---|
| `history_minutes` | Query parameter, `5–720`. |
| `User-Agent` | `doorman/<version>`. |
| `X-Doorman-Ts` | UTC Unix seconds. |
| `X-Doorman-Sig` | Ed25519 signature over the request method, target, and timestamp. |

## Failure behavior

| Failure | Stdout output | Exit code |
|---|---|---|
| DNS | `dial tcp: lookup api.doorman.run: no such host` | `1` |
| TLS | Go TLS certificate error text | `1` |
| Timeout | `context deadline exceeded` | `1` |
| `4xx` | `feed: status N` | `1` |
| `5xx` | one retry after 2s, then `feed: status N` | `1` |
| Invalid JSON | `feed: bad response` | `1` |
| Response too large | `feed: response too large` | `1` |
| Invalid signing seed | `doorman: invalid signing seed` | `1` |
| Redirect (`3xx`) | `feed: unexpected redirect` | `1` |

The default one-shot command never prints a partial reading, and its stderr
stays empty: either a complete reading is printed with exit `0`, or an error
line is printed to stdout with exit `1`. `doorman watch` writes fetch errors and
the optional BEL from `--bell` to stderr while continuing to poll. See
[output and JSON](output.md) and [troubleshooting](troubleshooting.md) for
details.

## Security model

Key boundaries at a glance:

- TLS between the CLI and the edge, verified against the OS trust store.
- Signed requests with a ±120-second UTC timestamp window.
- Origin isolated behind an outbound tunnel.
- Read-only sensor store handle.
- Client-side redirect refusal and a bounded response.

The request-signing seed is a build constant; it filters stray traffic and is
not a user credential. See [security model](security-model.md) for the full
threat model and [SECURITY.md](../SECURITY.md) for reporting vulnerabilities.

## Versioning

The CLI and the hosted feed are versioned separately:

- The feed remains backward compatible with supported `1.x` clients.
- JSON fields and CLI flags are additive within `1.x`.
- Human output may evolve for readability; scripts should use `--json`.
- There is one release channel (`1.x`) and no auto-update.

See [compatibility](compatibility.md) and [release process](release-process.md)
for full details.

## Scope

- No accounts, organizations, login sessions, or per-user tokens.
- No write API for the sensor.
- No local database or queue.
- No webhook delivery, alerting, or scheduled jobs.
- No service mesh or message bus.

The system is one CLI, one edge, one feed process, and one read-only sensor
view. That simplicity is intentional; see [design notes](design-notes.md).
