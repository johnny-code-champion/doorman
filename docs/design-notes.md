# Design notes

I'm Adam Bellevue. `doorman` is a small, personal tool on purpose. I built it
for my office in London and use it there. These are the decisions behind it, in
the order they matter.

## One question, one screen

The product question is: "Is anyone in the office right now?" Every design
choice follows from that.

A dashboard answers many questions at once. It is useful when you are already at
a desk and want to explore trends. `doorman` answers one question in the second
before you close your laptop or walk out the door. It does not ask you to read a
chart, choose a date range, or find the right browser tab.

The output is four lines because four lines fit in a glance:

1. Is anyone there?
2. How loud is it?
3. How has the last hour looked?
4. How fresh is the data?

Anything beyond that is a different product.

## The terminal is the UI

There is no web app, no menu bar icon, and no mobile app. The terminal is not a
compromise; it is the right surface for a tool you use for two seconds.

That constraint pays for itself:

- It works over SSH.
- It works in a shell script.
- It works in a pipeline.
- It has no login, no session, no cookie, and no onboarding flow.
- It is fast because there is nothing to render.

A GUI adds a window, an icon, an update path, and OS permission prompts. None of
those make the answer better.

## Boring is a feature

The binary is static. The request is a signed HTTPS `POST`. The response is JSON. The
output is plain text. There is no theme, no configuration file, and no
background process.

Boring systems fail in boring ways. When something goes wrong, the output is a
single line of text and exit code `1`. You can read it, paste it into a bug
report, or match it in a script without digging through log files.

## Errors belong on stdout

The tool has one output stream. A reading is the output; an error is also the
output. This makes shell redirection simple:

```sh
doorman > reading.txt
```

If it fails, `reading.txt` contains the failure reason rather than an empty
file. The exit code is still `1`, so scripts branch cleanly on success or
failure.

Stderr stays empty. That is unusual for a Unix CLI, but it removes the "which
stream did the error go to?" ambiguity and prevents `2>/dev/null` from silently
swallowing failures.

## No color, no spinner, no animation

Color assumes an interactive color terminal. It also causes friction in pipes,
pagers, log files, and saved output.

The reading uses Unicode block glyphs (`▁` through `█`) for the sparkline
because they carry data rather than decoration. There are no ANSI escape
sequences anywhere in the output. A monochrome terminal gets the same reading as
a color one.

There is no spinner because a request finishes quickly. A spinner would
flash faster than you can read it and pollute piped output.

## History is a sparkline, not a chart

The history line is deliberately coarse: one glyph per five-minute bucket,
scaled to the busiest bucket in the requested window. It answers "was it busy
earlier?" without axes, labels, or a cursor.

Scaling to the window's maximum is an intentional trade-off. It keeps both a
quiet morning and a busy afternoon legible, at the cost of hiding absolute
differences between separate runs. That works because the question is local:
"compared with the rest of this window, how does now look?"

When you need exact peak counts per bucket, use `--json` and read the `history`
array. See [output and JSON](output.md) and [shell recipes](recipes.md).

## Stable JSON, loose human output

The human block is allowed to evolve. Wording, labels, or long-window formatting
may be refined for readability. It is written for eyes, and eyes adapt.

The `--json` object is the contract. Field names and types stay stable within
`1.x`, new fields are additive, and parsers must ignore unknown keys. That gives
scripts and automation a reliable surface without freezing human prose. See
[compatibility](compatibility.md) for the full contract.

## No account, no config

There is no sign-up, no API key, no team, no organization, and no billing. The feed
is single-tenant: it serves one office, and the client already knows where the
feed lives.

This is a deliberate simplification. Accounts bring login flows, token storage,
revocation, and account recovery. For one office, none of that earns its keep.

The only feed override is `DOORMAN_API`, meant for a staging feed or a local
mock server. It is an environment variable rather than a configuration file,
because a file is another surface to parse, document, and misconfigure.

## One release channel

There is one stable line: `1.x`. There is no beta channel, no nightly build, and
no canary track. Homebrew is the primary update path, and the binary never
checks for updates in the background.

A small CLI does not need a release train. It needs a clear version you can put
in a bug report and a pinned SHA-256 checksum you can verify. See
[release process](release-process.md).

## Watch mode is explicit

`doorman watch` is a foreground loop, not a daemon. It prints each reading with
the sensor timestamp, uses a visible interval, and stops when you close the
terminal. That keeps the request cadence and staleness in front of you instead
of hiding them in a service.

## What I left out

- **Background polling and push notifications.** `watch` runs in the foreground;
  a daemon, Slack bot, or push alert at 9 a.m. is a different product.
- **Dashboards, GUIs, and widgets.** No web UI, mobile app, browser extension,
  or menu bar widget. Four terminal lines are enough.
- **Themes, color, and config files.** No styling options or dotfiles to manage.
- **Multi-office switching.** One feed, one office. Multi-office support is a
  later candidate on the [roadmap](roadmap.md), not a current complication.
- **Self-hosted server.** The hosted feed is the product today, while the thin
  client keeps a future self-hosted feed possible without changing the CLI.
- **Native Windows build.** WSL runs the Linux static binary without a separate
  installer or packaging pipeline.

## Naming

A doorman knows whether anyone is in the building and does not make a production
of it. The name matches the job: a small, familiar checkpoint at the door.

The binary is `doorman`, the feed is `api.doorman.run`, and the tap is
`johnny-code-champion/tap`. There is no product family, suite, or platform
brand. One tool, one name.

## Compatibility promises

- Supported `1.x` clients keep working against the hosted feed.
- JSON fields and CLI flags are additive within `1.x`.
- Human output may evolve for readability.
- Archive checksums are pinned per build; a rebuilt binary gets a new checksum.

Breaking changes wait for `2.0`. See [compatibility](compatibility.md) for the
canonical list.

## Why four lines, in that order

The visual order is intentional:

```text
office
noise
history
updated
```

`updated` comes last because it qualifies everything above it. If the timestamp
is old, the first three lines describe the past, not the present. Putting it at
the bottom keeps the common case fast to scan and the stale case unmistakable.
