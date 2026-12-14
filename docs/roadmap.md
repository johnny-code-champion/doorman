# Roadmap

`doorman` is intentionally small. This roadmap is short because most features
would turn it into a different tool. Items below describe current direction,
not scheduled release dates or commitments.

## Near term

- **Better long-window rendering.** A 12-hour sparkline (`--history 720`) has
  up to 144 buckets, which wraps in most terminals; a compact representation
  for long windows is under consideration.
- **Improved digest view.** The current summary is a first pass; future
  refinements focus on clearer summaries of peak periods and quiet stretches
  across longer windows.
- **Broader install coverage.** A native Windows build and a signed Linux
  package are candidates, not commitments.
- **Documentation depth.** Expanding practical examples, troubleshooting
  coverage, and edge-case notes as real usage surfaces them.

## Later

- **Self-hosted feed.** The CLI is already thin and decoupled from the feed. A
  self-hosted feed reading a local sensor store would make `doorman` usable
  outside a single office without changing the client.
- **Multi-office selection.** A lightweight selector (likely a `--feed` flag or
  environment variable) without turning the CLI into a dashboard or adding a
  configuration file.
- **Machine-readable health command.** A clean way for scripts to check feed
  reachability without parsing error strings.

## Non-goals

These are deliberate omissions, not backlog items:

- A web dashboard.
- A mobile app.
- A menu bar widget.
- A Slack or Teams bot.
- Push notifications.
- A watch mode or built-in polling loop.
- Themes or color output.
- A configuration file.
- Accounts, teams, or billing.
- Cloud-stored settings or preferences.
- A browser extension.

If one of these is essential for your workflow, build it as a small wrapper or
separate tool on top of `doorman --json`; see [shell recipes](recipes.md) for
starting points.

## Versioning

- `1.x` is the stable line.
- CLI flags and JSON fields are additive within `1.x`.
- Breaking changes wait for `2.0`.
- There is one release channel and no auto-update; Homebrew and `install.sh`
  are the update paths.

See [compatibility](compatibility.md), [release process](release-process.md),
and [CHANGELOG.md](../CHANGELOG.md).

## How decisions get made

Every proposal faces one filter: does this help someone answer "is anyone in
the office?" faster, with less setup, or with more trust in the answer?

If the answer is no, it stays out. See [design notes](design-notes.md) for the
reasoning behind the current scope.
