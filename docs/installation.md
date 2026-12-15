# Installation

`doorman` is a single static binary. There is no runtime, no background service
to enable, and no configuration file.

## Requirements

| | |
|---|---|
| macOS | 13 Ventura or newer; Apple silicon (`arm64`) or Intel (`amd64`) |
| Linux | `x86_64` or `arm64`; glibc or musl |
| Network | HTTPS to `api.doorman.run:443` |
| Disk | about 5.5 MB (binary is 5.4–5.9 MB depending on platform) |
| Privileges | none; installs in user space |

Windows is not currently built. WSL works because the Linux binary runs
unchanged. See [compatibility](compatibility.md#platforms) for the full platform
matrix.

The release is a stripped static Go build. The CLI source is in this
repository.

The client does not need an account, a token, a VPN, or access to the office
network. It talks to the hosted feed over the public internet.

Installing with an AI coding agent? The README has an
[install-with-an-agent prompt](../README.md#install-with-an-agent).

`doorman` prints one reading and exits. `doorman watch` prints an initial reading
and refreshes in the foreground until you stop it with `Ctrl-C`.

## Homebrew (recommended)

```sh
brew install johnny-code-champion/tap/doorman
```

Homebrew may ask you to trust the tap the first time. If it does:

```sh
brew trust johnny-code-champion/tap
brew install johnny-code-champion/tap/doorman
```

Check the install:

```sh
which doorman          # /opt/homebrew/bin/doorman on Apple silicon
doorman --version      # doorman 1.2.0
doorman                # one reading
```

Homebrew verifies the downloaded archive SHA-256 from the formula. You do not
need to verify it again, but the checksums are listed below if you want to
check the archive yourself. `install.sh` verifies the downloaded archive against
its pinned SHA-256 before extracting it; for a manual download, compare the
archive against the table in [Verify a download](#verify-a-download). These
digests cover the release archive, not the installed binary.

## Shell installer

The installer is a POSIX shell script (`install.sh`). It detects the OS and
architecture, downloads the matching release archive with `curl`, verifies its
SHA-256 with `sha256sum` or `shasum`, and installs the binary to
`~/.local/bin/doorman`.

```sh
curl -fsSL https://raw.githubusercontent.com/johnny-code-champion/doorman/main/install.sh | sh
```

If you prefer to inspect the script before running it:

```sh
curl -fsSL https://raw.githubusercontent.com/johnny-code-champion/doorman/main/install.sh -o install.sh
less install.sh
sh install.sh
```

The script does not use `sudo`. If `~/.local/bin` is not on your `PATH`, add it:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Add that line to `~/.zshrc` (zsh) or `~/.bashrc` (bash) to make it persistent,
then confirm:

```sh
doorman --version      # doorman 1.2.0
```

## Verify a download

Release archives are published on the
[releases page](https://github.com/johnny-code-champion/doorman/releases). Every
archive has a SHA-256 digest in the [1.2.0 release notes](releases/1.2.0.md) and
in the table below.

| Archive | SHA-256 |
|---|---|
| `doorman-v1.2.0-darwin-arm64.tar.gz` | `8ecfac6121cca38957e41898b7661a59f093d5639f06af3c20b460b0a753a01c` |
| `doorman-v1.2.0-darwin-amd64.tar.gz` | `6c02cd1325db53bbb26ca4d06d44c559678a7c8c216dc703f01689ce1e76800c` |
| `doorman-v1.2.0-linux-amd64.tar.gz` | `2ef55ed564e1e71a8d5f98b935a688f7b8a77340b30865d8e8b28aa63ebe2e1b` |
| `doorman-v1.2.0-linux-arm64.tar.gz` | `bc38fc5a58c96544955047fea23cf2173fa576d1a95d9e841d918993006a456e` |

On macOS:

```sh
shasum -a 256 doorman-v1.2.0-darwin-arm64.tar.gz
```

On Linux:

```sh
sha256sum doorman-v1.2.0-linux-amd64.tar.gz
```

Compare the output with the table. A mismatch means the download was truncated
or altered; download it again before using it. To install from a manual
download, unpack the verified archive with `tar -xzf`, make the extracted binary
executable, and place it on your `PATH` as `doorman`.

Each release archive contains a single executable named for its platform (for
example, `doorman-darwin-arm64`), packaged without macOS extended attributes or
local user metadata. For how checksums are published and updated across
releases, see [release process](release-process.md) and
[security model](security-model.md).

## Upgrade

Check which version is installed:

```sh
doorman --version
```

With Homebrew:

```sh
brew update
brew upgrade doorman
```

With a manual install, rerun `install.sh`; it verifies the new archive and
replaces `~/.local/bin/doorman` in place.

There is one stable release channel (`1.x`). The client does not check for
updates and does not auto-update. See [compatibility](compatibility.md) and
[release process](release-process.md) for upgrade guarantees.

## Uninstall

With Homebrew:

```sh
brew uninstall doorman
```

Optionally remove the tap if you no longer need it:

```sh
brew untap johnny-code-champion/tap
```

With a manual install:

```sh
rm -f "$HOME/.local/bin/doorman"
```

There is no daemon or launchd job to clean up, and no user-editable settings to
migrate.


## Homebrew notes

- On Apple silicon, Homebrew installs to `/opt/homebrew`. On Intel, it installs
  to `/usr/local`. If `doorman` is "not found" after a successful install, check
  which Homebrew prefix is on your `PATH`.
- If Homebrew refuses the tap with a trust warning, run
  `brew trust johnny-code-champion/tap` once.
- `brew test doorman` runs the formula's smoke test (`doorman --version`).
- The tap contains the formula and a short README. Release archives live on the
  [doorman repository's releases page](https://github.com/johnny-code-champion/doorman/releases).
- If `doorman` resolves to an unexpected copy, check `command -v doorman`,
  `type -a doorman`, and `brew list --versions doorman`. Do not maintain both a
  manual install and a Homebrew install. After installing, reset shell command
  lookup with `hash -r` (bash/zsh) or `rehash` (zsh) if an old path is still
  found; fish does not cache command paths, so no action is needed there.

## Air-gapped and proxy setups

The client honors the standard `HTTPS_PROXY`, `HTTP_PROXY`, and `NO_PROXY`
environment variables. A proxy that terminates TLS and redirects requests will
trigger `feed: unexpected redirect`; see [troubleshooting](troubleshooting.md)
and [security model](security-model.md).

For an air-gapped or restricted machine, download the archive and its SHA-256
digest on a connected machine, copy both across, verify the checksum, unpack
the binary, and place it on your `PATH` as `doorman` (`chmod 0755`). No other
files are required.
