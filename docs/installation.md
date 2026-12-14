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
doorman --version      # doorman 1.1.0
doorman                # one reading
```

Homebrew verifies the archive SHA-256 from the formula. You do not need to
verify it again, but the checksums are listed below if you want to check them
yourself.

## Manual install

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
doorman --version      # doorman 1.1.0
```

## Verify a download

Release archives are published on the
[releases page](https://github.com/johnny-code-champion/doorman/releases). Every
archive has a SHA-256 digest in the [1.1.0 release notes](releases/1.1.0.md) and
in the table below.

| Archive | SHA-256 |
|---|---|
| `doorman-v1.1.0-darwin-arm64.tar.gz` | `eaf53d35f767b592f61ca8c3c7b84f069f25466c992ad49e0c2e91d0d2ab90be` |
| `doorman-v1.1.0-darwin-amd64.tar.gz` | `9499800a7f6bba8acae4d7e90e1daaa6630a9cad9948a66bfee42894ea73760b` |
| `doorman-v1.1.0-linux-amd64.tar.gz` | `184de77aafc1ea1b7ee7defa9c2f7098ba6f32a106fb2568c89fd0a46acd09d7` |
| `doorman-v1.1.0-linux-arm64.tar.gz` | `e472319a206b425b8b05905b62b001a5e82d2f39b5fa798ba95b8dca4e0979f3` |

On macOS:

```sh
shasum -a 256 doorman-v1.1.0-darwin-arm64.tar.gz
```

On Linux:

```sh
sha256sum doorman-v1.1.0-linux-amd64.tar.gz
```

Compare the output with the table. A mismatch means the download was truncated
or altered; download it again before using it.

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
- The tap contains only the formula. Release archives live on this repository's
  releases page.

## Air-gapped and proxy setups

The client honors the standard `HTTPS_PROXY`, `HTTP_PROXY`, and `NO_PROXY`
environment variables. A proxy that terminates TLS and redirects requests will
trigger `feed: unexpected redirect`; see [troubleshooting](troubleshooting.md)
and [security model](security-model.md).

For an air-gapped or restricted machine, download the archive and its SHA-256
digest on a connected machine, copy both across, verify the checksum, unpack
the binary, and place it on your `PATH` as `doorman` (`chmod 0755`). No other
files are required.
