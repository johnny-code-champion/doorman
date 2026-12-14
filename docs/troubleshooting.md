# Troubleshooting

Start with the installed version, the exact output, and the exit code.
`doorman` writes errors to stdout and leaves stderr empty, so the line you see
is the whole story.

```sh
doorman --version
doorman; echo "exit: $?"
```

## `command not found: doorman`

The binary is installed, but its directory is not on `PATH`.

Apple silicon Homebrew:

```sh
export PATH="/opt/homebrew/bin:$PATH"
```

Intel Homebrew:

```sh
export PATH="/usr/local/bin:$PATH"
```

Manual install (`install.sh`):

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Add the matching line to `~/.zshrc` or `~/.bashrc` to make it persistent. If
you installed `doorman` in an existing shell session, refresh the shell's
command lookup table (`rehash` in zsh, `hash -r` in bash/sh), then check:

```sh
which doorman
doorman --version
```

See [installation](installation.md#homebrew-notes) for prefix details.

## DNS

```text
Post "https://api.doorman.run/api/v1/presence?history_minutes=60":
dial tcp: lookup api.doorman.run: no such host
```

The hostname did not resolve. Test resolution directly:

```sh
dig +short api.doorman.run
nslookup api.doorman.run
```

If `dig` returns an address but `doorman` still fails, macOS may be holding a
stored negative DNS answer. Flush it:

```sh
sudo dscacheutil -flushcache
sudo killall -HUP mDNSResponder
```

Then run `doorman` again. On Linux, check `/etc/resolv.conf`, `systemd-resolved`,
and any VPN split-DNS rules.

If you are behind a proxy, verify `HTTPS_PROXY`, `HTTP_PROXY`, and `NO_PROXY`:

```sh
printf 'HTTPS_PROXY=%s\nHTTP_PROXY=%s\nNO_PROXY=%s\n' "${HTTPS_PROXY:-}" "${HTTP_PROXY:-}" "${NO_PROXY:-}"
```

## `feed: status 403`

The feed rejected the request. Check three things in order:

1. **System clock.** Signed requests carry a UTC timestamp with a
   ±120-second window. Check your clock:

   ```sh
   date -u
   ```

   If the clock is off by more than two minutes, enable network time:
   - macOS: System Settings → General → Date & Time → "Set time automatically."
   - Linux: `timedatectl set-ntp true`.

2. **Environment override.** Confirm `DOORMAN_API` is not accidentally pointing
   at another host:

   ```sh
   printf 'DOORMAN_API=%s\n' "${DOORMAN_API:-}"
   ```

3. **Client version.** Run `doorman --version`. If you are running a build
   older than `1.0.3`, upgrade via Homebrew (`brew update && brew upgrade
   doorman`) or rerun `install.sh`.

## `feed: status 5xx`

The feed returned a server-side error (such as `500`, `502`, or `503`). The CLI
already waited two seconds and retried once before printing this line and
exiting `1`.

Wait a moment and run the command again. You can also check the health endpoint:

```sh
curl -sS https://api.doorman.run/api/v1/health
```

A healthy feed returns `{"ok":true}`. If `5xx` errors persist, open an issue
with the timestamp and exact status code.

## `feed: bad response`

The response was not valid JSON or exceeded the client's response
cap. The usual cause is a captive portal or proxy returning an HTML error page.

Check what the network returns from the health endpoint:

```sh
curl -sS https://api.doorman.run/api/v1/health
```

If `curl` prints HTML (such as a Wi-Fi login page or corporate proxy block
page) instead of `{"ok":true}`, complete the captive-portal login or fix the
proxy configuration.

## `feed: unexpected redirect`

The CLI refuses all HTTP redirects (`3xx`) so a proxy or captive portal cannot
silently rewrite the feed endpoint. Common causes:

- a captive portal intercepting outbound HTTPS,
- an HTTP-to-HTTPS proxy or corporate TLS inspection appliance issuing a
  redirect,
- `DOORMAN_API` set to an `http://` URL that redirects to `https://`.

Check `DOORMAN_API`, `HTTPS_PROXY`, and `NO_PROXY`, or test from another
network. See [security model](security-model.md) for why redirects are refused.

## Timeout

```text
context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

The feed did not respond within the 30-second client timeout. Check basic
connectivity:

```sh
curl -sS -m 10 https://api.doorman.run/api/v1/health
```

If `curl` answers quickly while `doorman` times out, a proxy may be buffering
or stalling the connection. Test without proxy variables:

```sh
env -u HTTPS_PROXY -u HTTP_PROXY doorman
```

## TLS errors

```text
tls: failed to verify certificate: x509: certificate signed by unknown authority
```

A proxy or network appliance is presenting a certificate not trusted by your
operating system. `doorman` verifies TLS against the OS trust store and has no
flag to disable certificate verification:

- macOS: system Keychain.
- Linux: `/etc/ssl/certs` or `/etc/pki/tls/certs`.

Install your organization's proxy root certificate in the OS trust store, or
bypass the proxy for `api.doorman.run`. See [security model](security-model.md).

## Stale reading

The four lines print and exit `0`, but `updated` is old.

That indicates the office sensor has not pushed a recent reading, not a bug in
the CLI. The feed keeps serving the last recorded reading, and the CLI prints
`updated` without hiding staleness.

If you need automated freshness checks in a script, see
[check for stale readings](recipes.md#check-for-stale-readings).

## Empty output

If `doorman` appears to print nothing, save stdout and the exit code
directly (portable across `sh`, `bash`, and `zsh`):

```sh
out=$(doorman)
status=$?
printf 'exit: %d\n%s\n' "$status" "$out"
```

If you redirected stdout to a file earlier, inspect that file; errors are
written to stdout, not stderr:

```sh
doorman > /tmp/reading.txt
echo "exit: $?"
cat /tmp/reading.txt
```

## Broken sparkline

If the history line renders boxes, question marks, or broken characters instead
of block bars (`▁▂▃▅▇█`):

- Check that your terminal locale uses UTF-8 (`locale` should show `UTF-8` for
  `LANG` or `LC_ALL`).
- Switch to a monospace font that includes Unicode block elements (`U+2581` to
  `U+2588`), or use `doorman --json` instead of the human sparkline.

## Unexpected history label

`--history` accepts `5–720` minutes (default `60`). The label rules are:

- `5–60`: `last hour`
- whole-hour multiples above `60` (`120`–`720`): `last Nh`
- other values above `60` (for example, `90`): `last Nm`

For example, `--history 30` still prints the label `last hour`, and values
outside `5–720` are clamped by the feed while the CLI prints the label for the
number you passed. See [usage](usage.md#history-windows).

## Checksum mismatch during install

If `install.sh` exits with `doorman: checksum mismatch`:

- A corporate proxy or captive portal may have returned an HTML page instead of
  the archive. Check with `curl -fsSLI https://github.com/johnny-code-champion/doorman/releases/download/v1.1.0/doorman-v1.1.0-darwin-arm64.tar.gz`
  (substituting your platform archive).
- A local copy of `install.sh` may be stale. Fetch the current script from
  `main` or verify the archive manually against
  [installation](installation.md#verify-a-download).

Published release checksums are updated with the archive; see [release process](release-process.md).

## macOS warning on a browser-downloaded archive

If you download a release archive through a web browser instead of Homebrew or
`curl`, macOS attaches a quarantine extended attribute to the downloaded file.
Using Homebrew or `install.sh` avoids this. If you download manually in a
browser, verify the SHA-256 against
[installation](installation.md#verify-a-download) before clearing quarantine
or moving the binary onto your `PATH`.

## Homebrew trust

Homebrew may ask you to trust a third-party tap before installing:

```sh
brew trust johnny-code-champion/tap
brew install johnny-code-champion/tap/doorman
```

If Homebrew installs an older version than expected, refresh your tap metadata:

```sh
brew update
brew upgrade doorman
```

## The binary is a static Go build

About 5.4–5.9 MB depending on the platform (roughly 5.5 MB on disk). That is a
static Go binary with the Go runtime and TLS stack included, so there is no
external runtime or shared library to install. The release is a stripped Go
build. See [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md).

## Still stuck

Open an issue using the checklist in [SUPPORT.md](../SUPPORT.md) and include:

- `doorman --version`
- `uname -s`, `uname -m`, and your OS version
- install method (Homebrew or `install.sh`)
- the exact command you ran
- the exact output and exit code
- the result of `curl -sS https://api.doorman.run/api/v1/health`

Do not paste secrets; the client does not use any. For security issues, use a
GitHub security advisory instead of a public issue; see
[SECURITY.md](../SECURITY.md). For documentation fixes, see
[CONTRIBUTING.md](../CONTRIBUTING.md).
