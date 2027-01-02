# ollygarden

CLI client for the OllyGarden REST API. Query services, insights, analytics, and manage API keys and webhooks from your terminal.

This is the actively maintained public OllyGarden CLI. Repository-specific development and safety guidance lives in [AGENTS.md](AGENTS.md); contribution expectations are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Install

**macOS / Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/ollygarden/ollygarden-cli/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/ollygarden/ollygarden-cli/main/install.ps1 | iex
```

The installer selects the correct architecture, verifies the release checksum,
installs to `%LOCALAPPDATA%\OllyGarden`, and adds it to your user `Path`.

To install manually, download a Windows zip from
[releases](https://github.com/ollygarden/ollygarden-cli/releases/latest),
extract it, and add its directory to your user `Path`.

**From source** — `go install github.com/ollygarden/ollygarden-cli/cmd/ollygarden@latest` (reports version `dev`). Source builds require access to the private `go.olly.garden` Go modules (set `GOPRIVATE=go.olly.garden/*` and configure git credentials for the OllyGarden GitHub organization); without that access, install a release binary instead.

Both installers honor `OLLYGARDEN_VERSION` and `OLLYGARDEN_INSTALL_DIR`.

Release binaries can update themselves on macOS, Linux, and Windows:

```bash
ollygarden update
```

The command verifies the release checksum and staged binary before replacing
the current executable. Homebrew or other package-manager installations that
use a symlink must be updated through that package manager. Development builds
reporting version `dev` should be refreshed with `go install` instead.

Release builds also check for a newer stable version during normal interactive
commands. The check runs concurrently and failures stay silent. When an update
is available, the CLI prints:

```text
Update Available
New version v0.3.0 is available. Run `ollygarden update`.

Changelog: https://github.com/ollygarden/ollygarden-cli/releases/tag/v0.3.0
```

The notice is suppressed for `--json`, `--quiet`, non-interactive output,
help, version, completion, and update commands.

## Configuration

Two important environment variables should be set depending on the environment you are working in. The URL and API key differ by environment.

| Setting | Flag | Env var | Default |
|---------|------|---------|---------|
| API key | — | `OLLYGARDEN_API_KEY` | *(required)* |
| API URL | `--api-url` | `OLLYGARDEN_API_URL` | `https://api.ollygarden.cloud` |

To point at a different environment (e.g. internal):

```bash
export OLLYGARDEN_API_URL=https://api.internal.ollygarden.cloud
ollygarden services list
```

Or per-command:

```bash
ollygarden services list --api-url https://api.internal.ollygarden.cloud
```

Flag takes precedence over env var, which takes precedence over the default.

## Auth

Save credentials to disk so you don't have to export `OLLYGARDEN_API_KEY` in every shell:

```bash
# Interactive (hidden prompt):
ollygarden auth login

# Or pipe a token:
echo "$OLLYGARDEN_API_KEY" | ollygarden auth login

# Or read from a file:
ollygarden auth login --token-file /path/to/token
```

Get a token at <https://ollygarden.app/settings>.

Multiple contexts (e.g. for different orgs or environments) coexist in one config:

```bash
ollygarden auth login --context prod
ollygarden auth login --context internal --api-url https://api.internal.ollygarden.cloud
ollygarden auth use-context prod
ollygarden auth list-contexts
```

Per-invocation override without changing the active context:

```bash
ollygarden --context internal services list
```

Show what's active (probes the API by default):

```bash
ollygarden auth status            # validates the token via /organization
ollygarden auth status --no-probe # offline check
```

Remove credentials:

```bash
ollygarden auth logout                       # remove current context
ollygarden auth logout --context internal    # remove a specific context
ollygarden auth logout --all --confirm       # remove everything
```

**Storage:** YAML at `os.UserConfigDir()/ollygarden/config.yaml` with mode `0600`. Override the path with `OLLYGARDEN_CONFIG`.

**Precedence:** `OLLYGARDEN_API_KEY` env var (when set) always wins over saved contexts, so CI runs and ad-hoc invocations continue to work.

## Usage

```bash
ollygarden organization                        # your org tier, features, score
ollygarden api-keys list                       # list active API keys (masked)
ollygarden api-keys create --description "CI" # create a one-time API key
ollygarden api-keys revoke <api-key-id>        # revoke with interactive confirmation
ollygarden services list                       # all services
ollygarden services get <service-id>           # single service details
ollygarden insights list --status active       # active insights
ollygarden insights list --insight-type missing-service-name
ollygarden services grouped --view service --max-score 50 --sort score
ollygarden rose findings list --dismissed all  # include dismissed findings
ollygarden rose executions findings <execution-id> # canonical per-run findings
ollygarden rose executions agent-events <execution-id> --after-seq 42 # poll newer events
ollygarden rose executions review <repository-id> # schedule a code review
ollygarden rose executions fix <repository-id> --finding-id <finding-id>
ollygarden rose executions instrument <repository-id> --type minimum
ollygarden insights summary <insight-id>       # AI-generated summary
ollygarden analytics services --period 7d      # per-service telemetry for the last 168 complete hours
ollygarden analytics log-volume --period 24h  # organization log volume by severity
ollygarden services log-volume <id> --period 7d # service log volume by severity
ollygarden update                              # install a newer stable CLI release
ollygarden webhooks create --name alerts \
  --url https://example.com/hook               # create a webhook
```

Every command supports `--help` for full flag details.

## Analytics Widgets

The `analytics` group also reads OllyGarden's Magnolia telemetry analysis:
per-widget answers precomputed once per sampler run and served by the v3 API.
The organization is resolved from your authentication, and results describe
the most recent completed run (the `Run date` in the output), not live data.

```bash
ollygarden analytics summary            # per-signal totals and service counts
ollygarden analytics log-severities     # log records by severity and environment
ollygarden analytics log-duplication    # total vs unique log bodies, dedup potential
ollygarden analytics log-patterns       # most frequent normalized log bodies
ollygarden analytics span-names         # span counts by service, kind, and name
ollygarden analytics traces             # largest traces by span count
ollygarden analytics service-traces     # span and trace counts per service
ollygarden analytics service-logs       # log record counts per service
ollygarden analytics service-metrics    # metric datapoints per service by instrument type
ollygarden analytics metrics-gauge      # gauge metrics with value diversity
ollygarden analytics metrics-sum        # sum metrics with value diversity
ollygarden analytics metrics-histogram  # histogram metrics with value diversity
```

Until your organization's first sampler run completes, these commands exit
with code 4 and `report not ready`. With `--json` each command prints the
widget envelope (`orgId`, `runDate`, `generatedAt`, `data`) unmodified.

## Output Modes

```bash
ollygarden services list                       # human-readable tables (default)
ollygarden services list --json                # full API JSON envelope
ollygarden services list --json | jq '.data'   # pipe to jq
ollygarden services list -q                    # quiet: exit code only
```

## Pagination

All list commands support `--limit` and `--offset`:

```bash
ollygarden services list --limit 10 --offset 20
```

## Shell Completion

```bash
ollygarden completion bash > /etc/bash_completion.d/ollygarden
ollygarden completion zsh > "${fpath[1]}/_ollygarden"
ollygarden completion fish > ~/.config/fish/completions/ollygarden.fish
```

## Development

Use the Go version declared in `go.mod`. Before submitting changes, follow the
validation and CLI compatibility rules in [CONTRIBUTING.md](CONTRIBUTING.md) and
keep command behavior synchronized with [specs/CLI.md](specs/CLI.md).
Maintainer release instructions are in [docs/RELEASING.md](docs/RELEASING.md).

## License

[Apache License 2.0](LICENSE)
