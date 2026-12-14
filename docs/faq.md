# FAQ

### What is `doorman`?

A terminal command that answers whether anyone is in the office. It prints
occupancy, people estimate, last activity, relative noise, a short history
sparkline, and the sensor timestamp.

### Who makes `doorman`?

Adam Bellevue, a backend engineer in London. It is a personal tool for his
office.

### Is there an API?

The hosted feed is single-tenant and not a general-purpose REST API. The
supported programmatic interface is `doorman --json`; the JSON schema is in
[output and JSON](output.md).

### Can I self-host the feed?

Not yet. Because the client is thin and the feed is small, a self-hosted feed
is a later candidate on the [roadmap](roadmap.md). The CLI itself would not
need to change.

### Does it work outside the office network?

Yes. The CLI talks to the hosted feed over HTTPS on the public internet
(`api.doorman.run:443`). You do not need office Wi-Fi or a VPN.

### Do I need an API key or account?

No. There is no sign-up, login, user token, or configuration file. Requests
carry a request signature generated from an embedded signing seed as a
lightweight traffic filter, not as user authentication. See [security model](security-model.md).

### How fresh is the data?

A reading asks the feed for the current reading. The `updated` line is the
sensor's timestamp, not the time you ran the command. If `updated` is old, the
sensor feed is stale; the CLI reports the timestamp rather than hiding it. For
automated freshness checks, see [shell recipes](recipes.md#check-for-stale-readings).

### Why does it say empty when I am in the office?

The sensor estimates occupancy from sound and a coarse occupancy level. A quiet
person alone in a room may not register. `doorman` is a convenience tool, not a
security or access-control system.

### Does the sensor record audio or identify people?

No. The feed exposes aggregate status only: occupancy boolean, estimated people
count, relative noise score (`0–100`), humanized last activity, timestamp, and
five-minute peak speaker buckets. It does not serve audio recordings,
transcripts, or names. See [privacy](privacy.md).

### Can I get a one-line output without `jq`?

Yes:

```sh
doorman --format '{{.Status}}'
doorman --format '{{.People}} in, noise {{.Noise}}'
```

The token set is fixed and documented in [output](output.md#format-output).
`--format` and `--json` are mutually exclusive.

### Can I watch it continuously?

Yes:

```sh
doorman watch
doorman watch --interval 30s --changes-only
```

`doorman watch` polls until interrupted and prints a reading each time. It is a
foreground loop, not a daemon. See [usage](usage.md#watch-mode).

### Can I get a notification when someone arrives?

`doorman watch --bell` rings the terminal bell when occupancy or headcount
changes; it does not send a desktop or push notification. Push alerts require a
watcher and a delivery channel, which is a different product; see
[design notes](design-notes.md).

### Can I run it in a script or CI?

Yes. `doorman --json` is stable within `1.x`, and the exit code is `0` on
success and `1` on failure. Because errors go to stdout and stderr stays empty,
check the exit code before passing stdout to `jq`. See
[shell recipes](recipes.md).

### Why do errors go to stdout instead of stderr?

So the tool has a single output stream. Redirecting `doorman > reading.txt`
preserves the error message instead of writing an empty file, while exit code
`1` still signals failure to scripts. See [design notes](design-notes.md) and
[output and JSON](output.md).

### Will upgrading break my scripts?

Not within `1.x`. Existing `--json` field names and types and existing CLI
flags stay compatible across `1.x` releases; new fields are additive, so
parsers should ignore unknown keys. Breaking changes wait for `2.0`. See
[compatibility](compatibility.md).

### Does it auto-update?

No. There is one stable release channel (`1.x`), and the binary never checks
for updates in the background. Upgrade with `brew update && brew upgrade
doorman` or by rerunning `install.sh`. See [release process](release-process.md).

### Can I use it for more than one office?

One install points at one feed (`https://api.doorman.run`). The `DOORMAN_API`
environment variable lets you point at a staging feed or local mock, but there
is no multi-office switcher yet.

### Does it work on Windows?

Not natively. WSL runs the Linux static binary unchanged. A native Windows
build is a candidate on the [roadmap](roadmap.md), not a commitment. See
[compatibility](compatibility.md#platforms).

### Why is the binary about 5.5 MB?

It is a static Go binary with the Go runtime and TLS stack compiled in (about
5.5 MB on disk). The release is a stripped Go build. There is no external
runtime or shared library to install or manage. See
[installation](installation.md).

### Why is the binary garbled?

The feed is small and the client carries a fixed request-signing seed, so a
plainly readable binary is an easy template for an automated polling client.
Release builds are garbled and stripped of Go symbol names to make that copying
less convenient. It is a speed bump, not a security boundary: the seed still
ships in the binary, and the feed enforces its own limits. See
[security model](security-model.md).

### What does `noise: 42/100` mean?

It is a relative loudness score derived from the sensor's RMS level. `0` is a
quiet room; `100` is loud conversation. It is not calibrated dB SPL; use it to
compare moments, not to measure a room.

### Why does the history line look different at different times?

The sparkline scales to the busiest five-minute bucket in the requested window.
A quiet day and a busy day both use the full glyph range (`▁` to `█`) whenever
at least one bucket is non-zero. For exact bucket counts, use `--json`.

### Can I change the human output format?

The human block is fixed by design, with no theme, color, or template system.
Use `--json` and format it yourself with `jq` or a shell function; see
[shell recipes](recipes.md).

### Can I put it in my shell prompt or tmux status bar?

Yes, as long as you keep the result in your own wrapper (for example, with a
120-second TTL) instead of running `doorman` on every prompt. See
[status bars and shell prompts](recipes.md#status-bars-and-shell-prompts).

### Is there a mobile app, menu bar app, or Slack bot?

No. The terminal is the product. See [design notes](design-notes.md) for why.

### Does it collect analytics?

No. A signed request; the reading request carries no account or device
identifier, no cookies, and no telemetry. See [privacy](privacy.md).

### Can I alias it?

Yes:

```sh
alias office='doorman'
```

### What happens if the feed is down?

On a `5xx` response, the CLI waits two seconds and retries once. If it still
fails — or on any `4xx`, DNS, TLS, timeout, or redirect error — it prints the
error to stdout and exits `1`.

### Why the name `doorman`?

A doorman knows whether anyone is in the building and does not make a
production of it. The tool does the same thing in four lines.

### How do I report a bug?

Check [troubleshooting](troubleshooting.md) first, then open an issue following
[SUPPORT.md](../SUPPORT.md) with your version, platform, command, and exact
output. For a security issue, use a GitHub security advisory; see
[SECURITY.md](../SECURITY.md).

### Is there a changelog?

Yes: [CHANGELOG.md](../CHANGELOG.md), plus per-release notes such as
[1.2.0](releases/1.2.0.md).
