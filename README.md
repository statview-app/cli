# Statview CLI

A small, dependency-free command line tool to interact with the [Statview](https://statview.app)
API from your terminal, scripts, or CI. Distributed as a single static binary for macOS and Linux
(Ubuntu) — no PHP or other runtime required on the target machine.

Currently supports posting **timeline events**, mirroring `Statview::postToTimeline()` from the
[satellite](../satellite) package.

## Install

The quickest way — download and install the latest release for your platform:

```bash
curl -fsSL https://raw.githubusercontent.com/statview-app/cli/main/install.sh | sh
```

This detects your OS/architecture, grabs the matching binary from the latest
GitHub release, and installs it to `/usr/local/bin/statview`. Override the target
directory or pin a version with environment variables:

```bash
# install into a custom directory (no sudo needed)
STATVIEW_INSTALL_DIR="$HOME/.local/bin" \
  curl -fsSL https://raw.githubusercontent.com/statview-app/cli/main/install.sh | sh

# pin a specific version
STATVIEW_VERSION=v1.2.3 \
  curl -fsSL https://raw.githubusercontent.com/statview-app/cli/main/install.sh | sh
```

### Manual install

Alternatively, download the binary for your platform from the
[releases page](https://github.com/statview-app/cli/releases/latest) and drop it
on your `PATH`:

```bash
# e.g. on Ubuntu x86_64:
sudo install statview-linux-amd64 /usr/local/bin/statview

# on Apple Silicon macOS:
sudo install statview-darwin-arm64 /usr/local/bin/statview
```

### Build from source

```bash
make build      # produces ./statview for your current platform
make release    # cross-compile all platforms into ./dist
```

## Configuration

The CLI reads its credentials from the **`.env` file in the directory where you run it**, falling
back to real environment variables (which take precedence). This matches the satellite package, so
you can run it from the root of a project that already has Statview configured.

Set either the combined DSN:

```dotenv
STATVIEW_DSN=https://statview.app/your-project-id/your-api-key
```

or the individual variables:

```dotenv
STATVIEW_ENDPOINT=https://statview.app   # optional, defaults to https://statview.app
STATVIEW_PROJECT_ID=your-project-id
STATVIEW_API_KEY=your-api-key
STATVIEW_VERIFY_SSL=true                 # optional, set to false to skip TLS verification
```

Pushing metrics uses a **personal API token** instead of the project key
(generate one under Profile → API tokens in Statview). Set it separately:

```dotenv
STATVIEW_API_TOKEN=your-personal-token
```

## Usage

```bash
statview timeline post \
  --title "Deploy" \
  --body  "v1.2 is live" \
  --type  success
```

### Flags

| Flag      | Required | Default            | Description                                          |
|-----------|----------|--------------------|------------------------------------------------------|
| `--title` | yes      | —                  | Event title                                          |
| `--body`  | yes      | —                  | Event body / description                             |
| `--type`  | no       | `default`          | One of `default`, `info`, `danger`, `warning`, `success` |
| `--icon`  | no       | the type's emoji   | Override the emoji icon                              |

Each type has a default emoji: `default` 📣, `info` 💁‍♂️, `danger` 🚨, `warning` ⚠️, `success` ✅.

### Pushing metrics

Push custom numeric metrics into your project — they flow into the same
dashboards, history and alert rules as scraped metrics. This uses the personal
API token (`STATVIEW_API_TOKEN`), not the project key.

```bash
# a single metric
statview metrics push --code orders.today --value 1280 --type gauge --label "Orders today"
statview metrics push --code queue.depth --value 42 --unit ms

# many at once from a JSON file, or piped via stdin
statview metrics push --json metrics.json
cat metrics.json | statview metrics push --json -
```

The JSON document matches the API body:

```json
{
  "metrics": [
    { "code": "orders.today", "value": 1280, "type": "gauge", "label": "Orders today" },
    { "code": "queue.depth", "value": 42, "unit": "ms" }
  ]
}
```

| Flag      | Required | Default   | Description                                       |
|-----------|----------|-----------|---------------------------------------------------|
| `--code`  | yes¹     | —         | Metric code, e.g. `orders.today`                  |
| `--value` | yes¹     | —         | Numeric value                                     |
| `--type`  | no       | `stat`    | `stat` or `gauge`                                 |
| `--label` | no       | —         | Human-readable label                              |
| `--unit`  | no       | —         | Unit suffix, e.g. `ms` or `%`                     |
| `--at`    | no       | now       | Recorded-at timestamp (RFC3339)                   |
| `--json`  | no       | —         | Read `{"metrics": [...]}` from a file, or `-` for stdin |

¹ `--code` and `--value` are required together for a single metric, and are
mutually exclusive with `--json`.

## Upgrading

Update to the latest release in place:

```bash
statview upgrade          # download and install the latest version
statview upgrade --check  # only report whether a newer version exists
statview upgrade --force  # re-install even if already up to date
```

If `statview` is installed in a root-owned directory (e.g. `/usr/local/bin`),
run the command with `sudo`. Check the installed version with
`statview --version`.

## Development

```bash
make test    # run the test suite
make vet     # run go vet
make build   # build a local binary
```
