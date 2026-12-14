# Security model

`doorman` is a small CLI that talks to a single-tenant hosted feed.
This page describes its trust boundaries, transport and client protections,
binary verification chain, and explicit non-goals.

For reporting a vulnerability, scope, and response timelines, see
[SECURITY.md](../SECURITY.md). For what data is sent and logged, see
[privacy](privacy.md).

## Trust boundaries

```text
┌────────────────────┐   HTTPS (443)   ┌───────────────────┐   read-only   ┌──────────────┐
│ Local machine      │ ──────────────> │ Edge + hosted feed│ ────────────> │ Office       │
│ doorman CLI binary │ <────────────── │ api.doorman.run   │               │ sensor store │
└────────────────────┘      JSON       └───────────────────┘               └──────────────┘
```

| Boundary | Enforcement |
|---|---|
| Binary distribution | SHA-256 verification via Homebrew formula, `install.sh`, and published checksums. |
| Client to edge | TLS on port 443 verified against the operating system trust store; redirects refused. |
| Edge to origin | Outbound tunnel; origin accepts no direct inbound connections from the public internet. |
| Client to feed | Signed requests with a ±120-second timestamp window; validation before reading. |
| Feed to sensor store | Read-only handle; the feed never writes to the sensor store. |
| Feed to client | Bounded response; strict JSON decoding; plain-text output without ANSI escapes. |

## Transport security

All requests go directly to `https://api.doorman.run:443`.

- **HTTPS-only edge.** Requests to port 80 receive a `301` redirect to HTTPS.
  The CLI connects over HTTPS directly and never starts on plain HTTP unless
  you explicitly override `DOORMAN_API` for local testing.
- **System certificate store.** TLS certificates are verified using the
  operating system's root trust store (macOS Keychain; Linux `/etc/ssl/certs`
  or `/etc/pki/tls/certs`). No certificate bundle is embedded in the binary, and
  there is no flag to disable certificate verification.
- **No direct origin exposure.** The feed sits behind the Cloudflare edge and
  connects out through a tunnel rather than opening an inbound public port.

## Client-side protections

The reading request is bounded:

- **Redirect refusal.** The HTTP client does not follow `3xx` responses. If a
  captive portal, proxy, or intermediary tries to redirect the request, the
  command aborts with `feed: unexpected redirect` and exits `1`.
- **Bounded response.** The client refuses to buffer an unbounded response.
- **Bounded retries and timeout.** Requests time out after 30 seconds. A `5xx`
  response triggers at most one retry after two seconds; `4xx`, DNS, TLS, and
  redirect errors fail immediately without retrying.
- **User-space execution.** The binary requires no `sudo`, opens no listening
  ports, installs no daemon or background service, and requires no configuration
  file.
- **No terminal escape sequences.** Human output is plain text with Unicode
  block glyphs for the sparkline. No ANSI escape codes are emitted, which
  reduces risk when piping readings into terminals, logs, or pagers.

## Request signing and replay window

Requests to `/api/v1/presence?history_minutes=N` carry a short-lived UTC
timestamp and a signature. The feed checks that the timestamp is within
±120 seconds of UTC and verifies the signature before querying the sensor.

The signature is a lightweight traffic filter, not user authentication or an
access-control boundary.

The request-signing seed is a build constant, not a user credential. It can be
extracted from any release binary. There are no user accounts, login sessions,
or per-user API tokens.

Release binaries are garbled and symbol-stripped. The seed is still extractable;
the obfuscation only raises the cost of copying the client into an automated
poller. It is a traffic-filter speed bump, not a secrecy boundary, and the feed's
own validation and limits do the real work.

## Feed and sensor isolation

- The feed is single-tenant. It opens the sensor store with a read-only handle
  and has no write endpoint for the sensor store.
- Request validation runs before any sensor read.
- Readings expose aggregate status only (occupancy boolean, estimated people
  count, relative noise score, humanized last activity, timestamp, and
  five-minute peak speaker buckets). No audio recordings, transcripts, or
  personal identifiers exist in the response.

## Binary integrity and verification

`doorman` ships as a static binary with no runtime dependencies and no non-system
shared libraries to load at startup. Release archives contain a single platform binary
with no extended attributes and no local user metadata.

Integrity is verified before installation:

- **Homebrew:** verifies the downloaded archive's SHA-256 against the tap
  formula before unpacking.
- **Manual installer (`install.sh`):** embeds the expected SHA-256 for each
  supported platform and exits `1` on mismatch before unpacking anything.
- **Manual download:** compare `shasum -a 256` (macOS) or `sha256sum` (Linux)
  against the table in [installation](installation.md#verify-a-download) and
  [release notes](releases/1.0.4.md).

Published checksums are stable for a given archive. If an archive is rebuilt,
its checksum changes and the published tables are updated with it. The CLI also
has no auto-update mechanism and never downloads updates in the background. See
[release process](release-process.md) for the full verification chain.

## Explicit non-goals

`doorman` does not try to solve every security problem. In particular:

- **Compromised local host.** Anyone who can modify your `PATH`, replace local
  binaries, or set `DOORMAN_API` in your shell already controls your
  environment.
- **Confidentiality of office occupancy.** Because the CLI uses no user
  credentials, anyone who can reach `api.doorman.run` with a valid client build
  can read the feed. Do not treat occupancy output as confidential data.
- **Physical security or safety.** Occupancy is inferred from sound. Do not rely
  on `doorman` for access control, building security, employment monitoring, or
  emergency response. See [TERMS.md](../TERMS.md).
- **Bypassing corporate TLS inspection.** If your organization installs a root
  CA in the operating system trust store, the CLI trusts the OS store. If an
  intermediary redirects traffic instead, the CLI refuses the redirect and
  exits `1`.

## Related

- [SECURITY.md](../SECURITY.md) — vulnerability reporting, scope, and safe
  harbor.
- [Architecture](architecture.md) — components, request lifecycle, and failure
  behavior.
- [Privacy](privacy.md) — what is sent, what is not sent, and operational logs.
- [Release process](release-process.md) — archive packaging and checksum
  immutability.
