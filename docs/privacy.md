# Privacy

`doorman` is a small tool with a small data surface.

## What is sent

A reading request is a signed HTTPS request to `api.doorman.run`.
`doorman watch` repeats the same request once per interval. Each request
carries:

- the requested history window (`5–720` minutes),
- a UTC timestamp,
- a request signature (used as a traffic filter, not a user identifier),
- a `doorman/<version>` User-Agent string.

As with any HTTPS request on the public internet, standard transport metadata
(such as your network's IP address and TLS negotiation) is visible to the edge
and the feed. It is not linked to an account or device profile.

The response is the reading. There are no cookies, accounts, or login
sessions.

## What the reading request does not send

- No name, email address, account, or organization.
- No device identifier, installation identifier, or advertising ID.
- No location data beyond querying the office feed itself.
- No browsing history, contacts, or calendar data.
- No analytics events, crash reports, or telemetry beacons.

## What the reading contains (and does not contain)

The office sensor produces aggregate status only: whether anyone is detected,
an estimated people count, a relative loudness score (`0–100`), a humanized
last-activity time, a timestamp, and five-minute peak speaker buckets.

The feed does not serve audio recordings, transcripts, speaker identities, or
names.

## Accounts and tracking

There are no accounts. The CLI has no login, no user token, no cloud settings,
and no cookie jar. It does not call any third-party analytics service.

The feed is single-tenant: it serves one office and does not build a profile
across users.

## Logs

The hosted feed keeps short-lived operational logs: request time, HTTP status
code, latency, and error text. These logs are used to debug failures and check
whether the feed is healthy. They are not sold, shared for marketing, or used
for advertising.

The office sensor keeps a rolling history of aggregate occupancy and noise so
`--history` can return five-minute buckets. That rolling history belongs to the
office feed, not to individual CLI users.

## Transport

Traffic between the CLI and the Cloudflare edge is encrypted with TLS on port
443 and verified against the operating system trust store. The origin connects
through an outbound tunnel and does not accept direct inbound connections from
the public internet.

See [architecture](architecture.md) and [security model](security-model.md) for
transport details and client-side boundaries.

## Retention

Operational logs are short-lived. The sensor history is a rolling window whose
depth is managed by the office feed; `--history` accepts up to 720 minutes.

## Children

The tool is not directed at children and collects no personal data from them.

## Changes

If the data surface changes, this page is updated with the release and noted in
[CHANGELOG.md](../CHANGELOG.md). Usage terms are in [TERMS.md](../TERMS.md).

## Contact

For a privacy question, open an issue on the repository (see
[SUPPORT.md](../SUPPORT.md)). For a sensitive security or privacy report, open a
GitHub security advisory as described in [SECURITY.md](../SECURITY.md):

https://github.com/johnny-code-champion/doorman/security/advisories/new
