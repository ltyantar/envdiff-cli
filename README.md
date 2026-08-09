# envdiff-cli

Compare two captured environment files and report keys that were added, removed, or changed. Values are compared literally, so quoting and whitespace matter.

## Quick start

```sh
git clone https://github.com/ltyantar/envdiff-cli
cd envdiff-cli
go build -o envdiff .
```

## Example

Given `staging.env` and `production.env`:

```sh
$ ./envdiff --left staging.env --right production.env
only in left (1)
  - RESOLVER_FALLBACK=1.1.1.1
only in right (1)
  - ZONE_TTL=300
changed (2)
  ~ DNSSEC_MODE: off -> on
  ~ UPSTREAM: 9.9.9.9 -> 1.1.1.1
2 changed, 1 removed, 1 added
```

## How it works

`ParseEnv` reads `KEY=VALUE` lines, skipping blank lines and `#` comments. A leading `export ` and one pair of matching quotes are stripped, and later duplicates win. `Compare` then walks both maps and sorts each section by key so output stays stable across runs.

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `--left` | none | Path to the left capture (required) |
| `--right` | none | Path to the right capture (required) |
| `--format` | `text` | Output format: `text` or `json` |
| `--fail-on-diff` | `false` | Exit 1 when any difference is found |

The JSON format emits three arrays: `only_left`, `only_right`, and `changed`, each sorted by key.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Captures match, or differences found without `--fail-on-diff` |
| 1 | Differences found and `--fail-on-diff` is set |
| 2 | Bad flags, unreadable file, or malformed input |

## Development

```sh
gofmt -l .
go vet ./...
go test ./...
```

Tests cover parsing edge cases, the three difference categories, both output formats, and the CLI exit codes.

## Limitations

Values must stay on one line; multi-line values are not supported. There is no network access and no secret redaction, so treat captured files as sensitive.
