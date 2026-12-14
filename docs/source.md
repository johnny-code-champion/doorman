# Source

The CLI source is in this repository, maintained by Adam Bellevue. Release
binaries link one private Go module for signing.

## Layout

| Path | Contents |
|---|---|
| `cmd/doorman` | CLI entry point, flags, and output |
| `internal/reading` | Feed JSON parser and local formatter |
| `internal/wire` | HTTP request construction and response parsing |
| `internal/version` | Version constant |

## Signing module

The CLI builds, signs, and sends the HTTP request in `internal/wire`. The
private module `github.com/johnny-code-champion/doorman-signing` supplies the
build-time signing seed and checks the feed's response signature.

## Building

You need Go 1.27.5 and access to the private module. Set `GOPRIVATE` and
authenticate to GitHub:

```sh
export GOPRIVATE=github.com/johnny-code-champion/*
go build ./cmd/doorman
```

For local work against a checkout of the module, use a workspace:

```sh
go work init . <path-to-doorman-signing>
go build ./cmd/doorman
```

The parser package can be tested without the private module:

```sh
go test ./internal/reading
```

The release binaries are garbled and stripped Go builds; see the
[README](../README.md#why-the-release-is-garbled) for the anti-scraping
rationale. See [security model](security-model.md) for the signing seed's role.
