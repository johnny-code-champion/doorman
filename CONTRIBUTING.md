# Contributing

Thanks for helping improve `doorman`. This repository contains the CLI source,
documentation, and the shell installer. Release archives are published on the
Releases page. `doorman` is maintained by Adam Bellevue.

## What is welcome

- **Documentation fixes.** Typos, unclear explanations, broken links, and
  missing examples.
- **Troubleshooting reports.** A real error message, platform details, and the
  steps that resolved it.
- **Installer fixes.** POSIX shell portability improvements and clearer error
  messages in [install.sh](install.sh).
- **Client source fixes.** CLI flags, response parsing, and the HTTP client.
  Building from source also needs access to the private signing module; see
  [source](docs/source.md).
- **Bug reports.** Install failures, unexpected CLI output, and feed errors.

## Before you open an issue

1. Check the [FAQ](docs/faq.md) and [troubleshooting guide](docs/troubleshooting.md).
2. Search [existing issues](https://github.com/johnny-code-champion/doorman/issues).
3. Reproduce the issue on the latest release (`doorman --version`).
4. Record the exact command, stdout output, and exit code.

Use the [bug report template](.github/ISSUE_TEMPLATE/bug_report.md) and include:

- output of `doorman --version`
- `uname -s`, `uname -m`, and your OS version
- install method (Homebrew or `install.sh`)
- the exact command you ran
- the exact stdout output and exit code
- output of `curl -sS https://api.doorman.run/api/v1/health`

Avoid pasting unrelated tokens or secrets from your shell history. For security
vulnerabilities, report privately through [SECURITY.md](SECURITY.md).

## Documentation style

- Use sentence case for headings.
- Write in present tense and second person.
- Keep paragraphs short with one idea per paragraph.
- Ensure every command in a fenced shell block runs cleanly.
- Use plain, direct language focused on what the tool does.
- Use tables for comparisons and prose for explanations.
- Link to the canonical page instead of repeating long sections.

## Checking your changes

Before opening a pull request:

- Verify all relative links resolve to existing files.
- Run commands from any modified shell block in a terminal.
- If you edited `install.sh`, check POSIX `/bin/sh` syntax:

```sh
sh -n install.sh
```

## Pull requests

- Keep each pull request focused on one page or one fix.
- Fill out the [pull request template](.github/pull_request_template.md) and link
  any related issue.
- For documentation updates, include rendered text or a screenshot when layout
  changes.

I review pull requests on a best-effort basis; small documentation fixes
usually land quickly.

## Commit messages

Use imperative mood with a concise subject line. Add a blank line and body text
when extra context helps:

```text
fix history label for 90-minute windows
```

## Code of conduct

Be respectful, assume good intent, and keep feedback focused on the work.

## License

Contributions to documentation in this repository are licensed
under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). See
[LICENSE](LICENSE).
