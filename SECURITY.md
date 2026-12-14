# Security

## Supported versions

| Version | Supported |
|---|---|
| `1.0.x` (current: `1.0.4`) | Yes |
| `< 1.0` | No |

## Reporting a vulnerability

Please report security issues privately through a GitHub Security Advisory
instead of opening a public issue:

https://github.com/johnny-code-champion/doorman/security/advisories/new

Include as much of the following as you can:

- client version (`doorman --version`)
- OS and CPU architecture (`uname -s`, `uname -m`)
- minimal reproduction steps
- observed or potential impact
- affected component (CLI, release archive, installer, edge, or feed)

## What to expect

`doorman` is a small project maintained by Adam Bellevue on a best-effort
basis. There are no guaranteed response times and no bug bounty program.

- I acknowledge reports when triage starts and follow up once I reproduce the
  issue.
- For confirmed issues, I coordinate a fix or mitigation before public
  disclosure.
- Credit in the published advisory is available on request.

## Verifying downloads

Homebrew verifies archive SHA-256 digests automatically from the tap formula.
[install.sh](install.sh) verifies the archive SHA-256 digest before unpacking
the binary. Published checksums for the current release are listed in
[docs/installation.md](docs/installation.md#verify-a-download) and
[docs/releases/1.0.4.md](docs/releases/1.0.4.md).

If a downloaded archive fails checksum verification, delete the file and report
the mismatch rather than running the binary.

## Scope

In scope:

- `doorman` CLI binaries and published release archives
- the hosted feed at `api.doorman.run`
- the Homebrew formula and [install.sh](install.sh)
- documentation where wording could mislead a user into an unsafe action

Out of scope:

- the physical office sensor and local office network
- physical building access controls
- social engineering
- volumetric denial of service
- issues requiring prior compromise of the local machine

## Safe harbor

I will not pursue legal action for good-faith security research that avoids
privacy violations, data destruction, and service disruption. Avoid automated
load testing against `api.doorman.run`; a small number of requests is enough to
demonstrate most findings.

## Client request signature

The CLI uses no user accounts, API tokens, or personal credentials. Requests
carry a short-lived signature from a build-time seed, used to filter stray
traffic. The seed is not a user credential and is outside vulnerability scope.
