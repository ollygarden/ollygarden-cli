# OllyGarden CLI Specification v1

CLI client for the OllyGarden REST API.

## USAGE

```
ollygarden [global flags] <command> <subcommand> [args] [flags]
```

## 1. Command Tree

```
ollygarden
├── auth
│   ├── login                           # save credentials for a context
│   ├── logout                          # remove a context (or all)
│   ├── status                          # show active credential, optional probe
│   ├── use-context <name>              # set current-context
│   └── list-contexts                   # list saved contexts (no keys shown)
├── update                              # install latest stable CLI release
├── version                             # show CLI version and build info
├── organization                        # GET /organization
├── api-keys
│   ├── list                            # GET /api-keys
│   ├── create                          # POST /api-keys
│   └── revoke <id>                     # DELETE /api-keys/{id}
├── services
│   ├── list                            # GET /services
│   ├── grouped                         # GET /services/grouped
│   ├── search [query]                  # GET /services/search
│   ├── get <id>                        # GET /services/{id}
│   ├── versions <id>                   # GET /services/{id}/versions
│   ├── insights <id>                   # GET /services/{id}/insights
│   └── log-volume <id>                 # GET /services/{id}/analytics/log-volume
├── insights
│   ├── list                            # GET /insights
│   ├── get <id>                        # GET /insights/{id}
│   └── summary <id>                    # GET /insights/{id}/summary
├── analytics
│   ├── services                        # GET /analytics/services
│   ├── log-volume                      # GET /analytics/log-volume
│   ├── summary                         # GET /api/v3/magnolia/summary
│   ├── log-severities                  # GET /api/v3/magnolia/log-severities
│   ├── log-duplication                 # GET /api/v3/magnolia/log-duplication
│   ├── log-patterns                    # GET /api/v3/magnolia/log-patterns
│   ├── span-names                      # GET /api/v3/magnolia/span-names
│   ├── traces                          # GET /api/v3/magnolia/traces
│   ├── service-traces                  # GET /api/v3/magnolia/service-traces
│   ├── service-logs                    # GET /api/v3/magnolia/service-logs
│   ├── service-metrics                 # GET /api/v3/magnolia/service-metrics
│   ├── metrics-gauge                   # GET /api/v3/magnolia/metrics-gauge
│   ├── metrics-sum                     # GET /api/v3/magnolia/metrics-sum
│   └── metrics-histogram               # GET /api/v3/magnolia/metrics-histogram
└── webhooks
    ├── list                            # GET /webhooks
    ├── create                          # POST /webhooks
    ├── get <id>                        # GET /webhooks/{id}
    ├── update <id>                     # PUT /webhooks/{id}
    ├── delete <id>                     # DELETE /webhooks/{id}
    ├── test <id>                       # POST /webhooks/{id}/test
    └── deliveries
        ├── list <webhook-id>           # GET /webhooks/{id}/deliveries
        └── get <webhook-id> <did>      # GET /webhooks/{id}/deliveries/{did}
├── rose
│   ├── findings
│   │   ├── summary                     # GET /rose/findings/summary
│   │   ├── list                        # GET /rose/findings
│   │   ├── get <repo-id> <finding-id>  # GET /rose/repositories/{id} (finding extracted client-side)
│   │   ├── dismiss <repo-id> <finding-id> # PATCH /rose/repositories/{id}/findings/{finding-id}
│   │   └── restore <repo-id> <finding-id> # PATCH /rose/repositories/{id}/findings/{finding-id}
│   ├── repositories
│   │   ├── list                        # GET /rose/repositories
│   │   ├── get <id>                    # GET /rose/repositories/{id}
│   │   ├── activate <id>               # PATCH /rose/repositories/{id}
│   │   └── deactivate <id>             # PATCH /rose/repositories/{id}
│   └── executions
│       ├── review <repository-id>      # POST /rose/codebase/review/execute
│       ├── fix <repository-id>         # POST /rose/codebase/fix/execute
│       ├── instrument <repository-id>  # POST /rose/codebase/instrumentation/execute
│       ├── list                        # GET /rose/executions
│       ├── get <id>                    # GET /rose/executions/{id}
│       ├── agent-events <id>           # GET /rose/executions/{id}/agent-events
│       └── findings <id>               # GET /rose/codebase/findings?executionId={id}
```

## 2. Global Flags

| Flag | Env Var | Type | Default | Description |
|---|---|---|---|---|
| *(none)* | `OLLYGARDEN_API_KEY` | string | required if no saved context | API key (env-only). Still wins over saved contexts when set. |
| `--api-url` | `OLLYGARDEN_API_URL` | string | `https://api.ollygarden.cloud` | Base URL for the API |
| `--context` | `OLLYGARDEN_CONTEXT` | string | *(none)* | Use a specific saved context for this invocation |
| `--json` | | bool | `false` | Output raw JSON (full API response envelope) |
| `-q, --quiet` | | bool | `false` | Suppress all non-essential output |
| `-h, --help` | | bool | | Show help |
| `--version` | | bool | | Print version and exit |

**Precedence**: flag > env var > built-in default.

Auth: `Authorization: Bearer <key>` header. Key format: `og_sk_{6char}_{32hex}`.

## 3. Subcommand Reference

### 3.1 `ollygarden auth login`

```bash
ollygarden auth login [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--api-url`     | string | `https://api.ollygarden.cloud` | no | Inherited global flag. |
| `--context`     | string | derived from API URL host | no | Name to assign this context. Overwrites if it exists. |
| `--token-file`  | string | *(none)* | no | Read the token from this file path instead of stdin/TTY. |
| `--no-activate` | bool   | false | no | Save the context without setting it as current-context. |

Token input precedence: `--token-file` > non-TTY stdin > TTY prompt. Token shape `og_sk_[A-Za-z0-9]{6}_[a-f0-9]{32}` is enforced before any network call. The token is validated against `GET /api/v1/organization` before being persisted.

| API | `GET /api/v1/organization` (validation only) |
|---|---|

---

### 3.2 `ollygarden auth logout`

```bash
ollygarden auth logout [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--context`  | string | *(none)* | no | Name of the context to remove. |
| `--all`      | bool   | false    | no | Remove every saved context. |
| `--confirm`  | bool   | false    | no | Required for `--all` in non-interactive mode. |

When the last context is removed, the config file is deleted entirely.

---

### 3.3 `ollygarden auth status`

```bash
ollygarden auth status [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--no-probe` | bool | false | no | Skip the `GET /organization` validation probe. |

Exit codes: `0` if logged in (and probe succeeded if probing); `3` if no credential is configured or the probe got 401.

---

### 3.4 `ollygarden auth use-context <name>`

Sets `current-context` to the named context. Exit `4` if the name doesn't exist.

---

### 3.5 `ollygarden auth list-contexts`

```bash
ollygarden auth list-contexts
```

No additional flags. Columns: `CURRENT` (`*` marker), `NAME`, `API URL`. **Keys are never shown** — use `auth status` to see the active key.

---

### 3.6 `ollygarden organization`

```
ollygarden organization [flags]
```

No additional flags. Returns org tier, features, and instrumentation score.

| API | `GET /api/v1/organization` |
|---|---|

---

### 3.6a `ollygarden api-keys list`

```
ollygarden api-keys list [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--limit` | int | 50 | no | Max items (1-100) |
| `--offset` | int | 0 | no | Pagination offset |

Human columns: `ID`, `DESCRIPTION`, `KEY` (masked preview), `CREATED`, and
`LAST USED`. The response contains active keys only, newest first. Secret
material is never returned by this operation.

| API | `GET /api/v1/api-keys?limit=&offset=` |
|---|---|

---

### 3.6b `ollygarden api-keys create`

```
ollygarden api-keys create --description <text>
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--description` | string | | **yes** | Key description, trimmed to 1-100 characters |

The organization is derived from the current credential and cannot be selected
by a flag. Human output includes the new plaintext key and a stderr warning
that it cannot be retrieved again. `--json` returns Olive's untouched response
envelope, including the one-time `data.key`. `--quiet` follows the global
contract and suppresses all successful output, including the one-time key.

| API | `POST /api/v1/api-keys` |
|---|---|

---

### 3.6c `ollygarden api-keys revoke`

```
ollygarden api-keys revoke <api-key-id> [--confirm] [--force]
```

| Flag | Type | Default | Description |
|---|---|---|---|
| `--confirm` | bool | `false` | Bypass the prompt. Required when stdin is not a TTY. |
| `--force` | bool | `false` | Allow revocation when the target may be the current credential. Confirmation still applies. |

Use the UUID shown by `api-keys list`. The CLI looks up the active key and
shows its masked preview and quoted description before revocation. API key
literals in the description are redacted. When the preview matches the current
credential, or the CLI cannot safely compare previews, `--force` is required.
Distinct keys can share a preview. The CLI scans until an empty page when the
list response omits a total. If the total changes during a scan that misses the
target, the CLI retries the lookup once before reporting the result.

Human mode writes the confirmation prompt or, with `--confirm`, a brief notice
to stderr. Revocation success is reported on stderr. On `204 No Content`,
`--json` and `--quiet` produce no success output. `--quiet` still shows the
interactive confirmation prompt.

| API | `GET /api/v1/api-keys?limit=&offset=`, then `DELETE /api/v1/api-keys/{id}` |
|---|---|

---

### 3.7 `ollygarden services list`

```
ollygarden services list [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--limit` | int | 50 | no | Max items (1-100) |
| `--offset` | int | 0 | no | Pagination offset |

| API | `GET /api/v1/services?limit=&offset=` |
|---|---|

---

### 3.8 `ollygarden services grouped`

```
ollygarden services grouped [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--limit` | int | 50 | no | Max groups (1-100) |
| `--offset` | int | 0 | no | Pagination offset |
| `--sort` | string | `insights-first` (`score` with `--view service`) | no | Legacy: `insights-first`, `name-asc`, `name-desc`, `created-asc`, `created-desc`; service view: `score`, `name`, `insight_count`, `last_seen` |
| `--query` | string | | no | Filter service names (`q` in the API) |
| `--view` | string | | no | `service` for one row per service identity; automatically starts snapshot pagination |
| `--environment` | string | | no | Service view: restrict facts to one environment |
| `--min-score` | int | | no | Service view: minimum instrumentation score (0-100) |
| `--max-score` | int | | no | Service view: maximum instrumentation score (0-100) |
| `--has-insight-type` | string | | no | Service view: require an active insight of this exact type |
| `--order` | string | | no | Service view sort direction: `asc`, `desc` |
| `--snapshot` | bool | false | no | Start a mutation-stable snapshot (requires `--view service`) |
| `--cursor` | string | | no | Continue a snapshot with Olive's opaque cursor (requires `--view service` and the same filters/sort) |
| `--all` | bool | false | no | Read every page from one snapshot in human or quiet mode (requires `--view service`) |
| `--max-pages` | int | 0 | no | With `--all`, stop after N pages and release the unfinished snapshot; 0 means unlimited |

The service-identity filters, `--order`, and expanded sort fields (`score`,
`name`, `insight_count`, `last_seen`) require `--view service`. Legacy sort
fields cannot be combined with an explicitly selected service view. Minimum
score cannot exceed maximum score.

| API | `GET /api/v1/services/grouped?q=&view=&environment=&min_score=&max_score=&has_insight_type=&order=&limit=&offset=&sort=&snapshot=&cursor=`; bounded scans release with `DELETE /api/v1/services/grouped/snapshot` |
|---|---|

Snapshot pagination cannot be combined with a non-zero `--offset`. JSON mode returns one untouched API envelope so `meta.next_cursor` and `meta.snapshot_expires_at` remain available; continue by passing the cursor and the same query state. `--all` owns traversal and cleanup and therefore cannot be combined with `--json`. If `--max-pages` stops early, traversal fails after a page, or the process receives SIGINT/SIGTERM after a page, the CLI idempotently releases the unfinished snapshot. HTTP 410 means the cursor is invalid or expired: restart without a cursor or non-zero offset. HTTP 503 means snapshot capacity is temporarily exhausted; retry shortly or narrow the query.

---

### 3.9 `ollygarden services search`

```
ollygarden services search [query] [flags]
ollygarden services search --query <text> [flags]
```

Both positional arg and `--query` flag accepted. Positional takes precedence.

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--query` | string | | **yes** (or positional) | Search query |
| `--limit` | int | 20 | no | Max results (1-100) |
| `--offset` | int | 0 | no | Pagination offset |
| `--environment` | string | | no | Filter by environment |
| `--namespace` | string | | no | Filter by namespace |

Note: global `-q` is `--quiet`. No `-q` shorthand for `--query` to avoid ambiguity.

| API | `GET /api/v1/services/search?q=&limit=&offset=&environment=&namespace=` |
|---|---|

---

### 3.10 `ollygarden services get`

```
ollygarden services get <service-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `service-id` | UUID | **yes** | Service ID |

| API | `GET /api/v1/services/{id}` |
|---|---|

---

### 3.11 `ollygarden services versions`

```
ollygarden services versions <service-id> [flags]
```

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `service-id` | UUID | | **yes** | Service ID |
| `--limit` | int | 20 | no | Max versions (1-50) |

| API | `GET /api/v1/services/{id}/versions?limit=` |
|---|---|

---

### 3.12 `ollygarden services insights`

```
ollygarden services insights <service-id> [flags]
```

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `service-id` | UUID | | **yes** | Service ID |
| `--status` | string | `active` | no | Comma-separated: `active`, `archived`, `muted` |
| `--limit` | int | 50 | no | Max items (1-100) |
| `--offset` | int | 0 | no | Pagination offset |

| API | `GET /api/v1/services/{id}/insights?status=&limit=&offset=` |
|---|---|

### 3.12.1 `ollygarden services log-volume`

```
ollygarden services log-volume <service-id> [flags]
```

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `service-id` | string | | **yes** | Service ID |
| `--period` | string | `24h` | no | `1h`, `6h`, `12h`, `24h`, `7d`, or `30d` |

Human mode prints the period and total record count followed by severity, record-count, and percentage columns.

| API | `GET /api/v1/services/{id}/analytics/log-volume?period=` |
|---|---|

---

### 3.13 `ollygarden insights list`

```
ollygarden insights list [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--limit` | int | 20 | no | Max items (1-100) |
| `--offset` | int | 0 | no | Pagination offset |
| `--service-id` | UUID | | no | Filter by service |
| `--status` | string | | no | Comma-separated: `active`, `archived`, `muted` |
| `--insight-type` | string | | no | 1-100 comma-separated exact insight type names (each 1-128 characters) |
| `--signal-type` | string | | no | `trace`, `metric`, `log`, `resource` |
| `--impact` | string | | no | Comma-separated: `Critical`, `Important`, `Normal`, `Low` |
| `--date-from` | RFC3339 | | no | Filter `created_at` >= this date |
| `--date-to` | RFC3339 | | no | Filter `created_at` <= this date |
| `--sort` | string | `-created_at` | no | Prefix `+`/`-` for ASC/DESC. Fields: `detected_ts`, `created_at`, `updated_at`, `impact`, `signal_type` |
| `--snapshot` | bool | false | no | Start a mutation-stable snapshot |
| `--cursor` | string | | no | Continue with Olive's opaque cursor and the same filters/sort |
| `--all` | bool | false | no | Read every page from one snapshot in human or quiet mode |
| `--max-pages` | int | 0 | no | With `--all`, stop after N pages and release the unfinished snapshot; 0 means unlimited |

Human columns: `ID`, `TYPE`, `IMPACT`, `SIGNAL`, `SERVICE`, `CREATED`.
`CREATED` is `created_at`, the column `--date-from`/`--date-to` filter and the
default sort order on. `detected_ts`, when the problem was observed, can
differ from `created_at` by several days and stays available in JSON output.

`--signal-type` values name *where* the finding lives in the OTLP model, not
which signal carried the evidence: a resource-attribute finding is always
`resource`, even when what it describes is a metric or a log. Filtering on
`metric` will not return it, so an empty `--signal-type metric` result does
not mean there are no metric-related problems.

| API | `GET /api/v1/insights?limit=&offset=&service_id=&status=&insight_type=&signal_type=&impact=&date_from=&date_to=&sort=&snapshot=&cursor=`; bounded scans release with `DELETE /api/v1/insights/snapshot` |
|---|---|

Snapshot pagination cannot be combined with a non-zero `--offset`. JSON mode returns one untouched API envelope so `meta.next_cursor` and `meta.snapshot_expires_at` remain available; continue by passing the cursor and the same filters/sort. `--all` owns traversal and cleanup and therefore cannot be combined with `--json`. If `--max-pages` stops early, traversal fails after a page, or the process receives SIGINT/SIGTERM after a page, the CLI idempotently releases the unfinished snapshot. HTTP 410 means the cursor is invalid or expired: restart with `--snapshot`, no cursor, and no non-zero offset. HTTP 503 means snapshot capacity is temporarily exhausted; retry shortly or narrow the query.

---

### 3.14 `ollygarden insights get`

```
ollygarden insights get <insight-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `insight-id` | UUID | **yes** | Insight ID |

| API | `GET /api/v1/insights/{id}` |
|---|---|

---

### 3.15 `ollygarden insights summary`

```bash
ollygarden insights summary <insight-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `insight-id` | UUID | **yes** | Insight ID |

Returns an AI-generated summary for the insight. The summary includes contextual explanation of why the insight matters, its specific impact, and a recommended next step. Summaries are cached; on cache miss, a new one is generated via Lotus.

| API | `GET /api/v1/insights/{id}/summary` |
|---|---|

---

### 3.16 `ollygarden analytics services`

```
ollygarden analytics services [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--limit` | int | 50 | no | Max services (1-100) |
| `--period` | string | — | no | `24h`, `7d`, `30d`, or `90d`. Mutually exclusive with either explicit period bound |
| `--period-start` | string | — | no | Start of the period (RFC3339), rounded down to the hour. Needs `--period-end` |
| `--period-end` | string | — | no | Exclusive end of the period (RFC3339), rounded up to the hour. Needs `--period-start`, at most 90 days after it |
| `--service-name` | string | — | no | Only this service, in every namespace and environment |

The CLI converts a preset to RFC3339 UTC bounds. Its exclusive end is the most
recent UTC hour boundary, so it excludes the current partial hour. Each day in
a preset is 24 hours. An empty or unsupported preset, or a preset combined
with either explicit bound, exits with code 2 before making a request.

Without a period the command covers all retained history. Human mode prints the period and the organization total on stderr; the total and the percentages describe the whole organization, also when `--service-name` or `--limit` narrows the list.

| API | `GET /api/v1/analytics/services?limit=&period_start=&period_end=&service_name=` |
|---|---|

### 3.16.1 `ollygarden analytics log-volume`

```
ollygarden analytics log-volume [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--period` | string | `24h` | no | `1h`, `6h`, `12h`, `24h`, `7d`, or `30d` |

Human mode prints the period and total record count followed by severity, record-count, and percentage columns. Both log-volume commands return the complete API envelope in `--json` mode and no successful output in `--quiet` mode.

| API | `GET /api/v1/analytics/log-volume?period=` |
|---|---|

---

### 3.16a Analytics widget commands

```bash
ollygarden analytics summary
ollygarden analytics log-severities
ollygarden analytics log-duplication
ollygarden analytics log-patterns
ollygarden analytics span-names
ollygarden analytics traces
ollygarden analytics service-traces
ollygarden analytics service-logs
ollygarden analytics service-metrics
ollygarden analytics metrics-gauge
ollygarden analytics metrics-sum
ollygarden analytics metrics-histogram
```

These commands read the Magnolia per-widget analytics on API v3. Each widget
is precomputed once per sampler run, so responses describe the organization's
most recent run rather than live data. Olive derives the organization from
authentication, so no organization lookup or `--org-id` flag is needed, and
the CLI never sends the legacy `orgId` query parameter. The server-side
`limit` parameter is deprecated and ignored, so no `--limit` flag exists on
these commands.

The endpoints do not share the v1 envelope: every widget returns
`{orgId,runDate,generatedAt,data}`, where `data` is the widget-specific
payload. `--json` preserves the envelope without wrapping it. In human mode
each command prints the envelope header as key-value pairs (Organization, Run
date, Generated) followed by the widget payload: tables for row-shaped
widgets, key-value pairs for `summary` and `log-duplication`.

| Command | API |
|---|---|
| `analytics summary` | `GET /api/v3/magnolia/summary` |
| `analytics log-severities` | `GET /api/v3/magnolia/log-severities` |
| `analytics log-duplication` | `GET /api/v3/magnolia/log-duplication` |
| `analytics log-patterns` | `GET /api/v3/magnolia/log-patterns` |
| `analytics span-names` | `GET /api/v3/magnolia/span-names` |
| `analytics traces` | `GET /api/v3/magnolia/traces` |
| `analytics service-traces` | `GET /api/v3/magnolia/service-traces` |
| `analytics service-logs` | `GET /api/v3/magnolia/service-logs` |
| `analytics service-metrics` | `GET /api/v3/magnolia/service-metrics` |
| `analytics metrics-gauge` | `GET /api/v3/magnolia/metrics-gauge` |
| `analytics metrics-sum` | `GET /api/v3/magnolia/metrics-sum` |
| `analytics metrics-histogram` | `GET /api/v3/magnolia/metrics-histogram` |

A 404 `REPORT_NOT_READY` means no widget results exist for the organization
yet (or none at the schema version the server reads); it maps to exit code 4
like any other not-found error.

The v2 commands `analytics report` and `analytics findings`, and the v0.5.0
hidden aliases `magnolia report` / `magnolia findings`, were removed when the
API surface moved to v3. Findings have no v3 endpoint yet and are not
available from the CLI until one ships.

---

### 3.17 `ollygarden webhooks list`

```
ollygarden webhooks list [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--limit` | int | 50 | no | Max items (1-100) |
| `--offset` | int | 0 | no | Pagination offset |

| API | `GET /api/v1/webhooks?limit=&offset=` |
|---|---|

---

### 3.18 `ollygarden webhooks create`

```
ollygarden webhooks create --name <name> --url <https-url> [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--name` | string | | **yes** | Webhook name (max 255 chars) |
| `--url` | string | | **yes** | HTTPS URL for delivery |
| `--event-type` | string[] | `[]` (all) | no | Repeatable. Insight type IDs to subscribe to |
| `--environment` | string[] | `[]` (all) | no | Repeatable. Environments to subscribe to |
| `--min-severity` | string | `Low` | no | `Low`, `Normal`, `Important`, `Critical` |
| `--enabled` | bool | `false` | no | Disabled by default; pass `--enabled` to activate immediately |

| API | `POST /api/v1/webhooks` (JSON body) |
|---|---|

---

### 3.19 `ollygarden webhooks get`

```
ollygarden webhooks get <webhook-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `webhook-id` | UUID | **yes** | Webhook config ID |

| API | `GET /api/v1/webhooks/{webhook_id}` |
|---|---|

---

### 3.20 `ollygarden webhooks update`

```
ollygarden webhooks update <webhook-id> [flags]
```

All flags optional (partial update). Only provided flags are sent in the request body.

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `webhook-id` | UUID | | **yes** | Webhook config ID |
| `--name` | string | | no | New name |
| `--url` | string | | no | New HTTPS URL |
| `--event-type` | string[] | | no | Repeatable. Replaces event_types |
| `--environment` | string[] | | no | Repeatable. Replaces environments |
| `--min-severity` | string | | no | `Low`, `Normal`, `Important`, `Critical` |
| `--enabled` | bool | | no | Enable/disable |

| API | `PUT /api/v1/webhooks/{webhook_id}` (JSON body, partial) |
|---|---|

---

### 3.21 `ollygarden webhooks delete`

```
ollygarden webhooks delete <webhook-id> [--confirm]
```

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `webhook-id` | UUID | | **yes** | Webhook config ID |
| `--confirm` | bool | `false` | no | Skip interactive confirmation |

**Destructive operation** — see [Safety Rules](#7-safety-rules-for-destructive-operations).

| API | `DELETE /api/v1/webhooks/{webhook_id}` |
|---|---|

---

### 3.22 `ollygarden webhooks test`

```
ollygarden webhooks test <webhook-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `webhook-id` | UUID | **yes** | Webhook config ID |

| API | `POST /api/v1/webhooks/{webhook_id}/test` |
|---|---|

Human output shows `Success` and `Status Code`. Redirects are not followed, so a 3xx is shown as-is with `Success: false`. When the endpoint sent no response, `Status Code` is `0` and, when the API reports why, the output adds an `Error` row with its category (`blocked_destination`, `timeout`, `tls_error`, or `connection_failed`) and, for those known categories, a one-line `Hint` row. An unknown category is shown without a hint.

A delivery-level failure (`Success: false`) is a result, not a CLI error: the command exits `0`; scripts can check `--json` output with `jq -e .data.success`. When the stored URL is malformed or names a blocked host, the API rejects the request with HTTP 400 before connecting, and the command prints the API error and exits `2`. `--json` prints the API envelope unchanged.

---

### 3.23 `ollygarden webhooks deliveries list`

```
ollygarden webhooks deliveries list <webhook-id> [flags]
```

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `webhook-id` | UUID | | **yes** | Webhook config ID |
| `--limit` | int | 50 | no | Max items (1-100) |
| `--offset` | int | 0 | no | Pagination offset |

| API | `GET /api/v1/webhooks/{webhook_id}/deliveries?limit=&offset=` |
|---|---|

---

### 3.24 `ollygarden webhooks deliveries get`

```
ollygarden webhooks deliveries get <webhook-id> <delivery-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `webhook-id` | UUID | **yes** | Webhook config ID |
| `delivery-id` | UUID | **yes** | Delivery ID |

| API | `GET /api/v1/webhooks/{webhook_id}/deliveries/{delivery_id}` |
|---|---|

---

### 3.25 Rose commands — shared behavior

The `rose` subtree fronts the Rose agent-server via the API's pass-through
routes (`/api/v1/rose/*`). Because the API forwards Rose responses verbatim,
these commands deviate from the rest of the CLI in two ways:

- **Pagination lives inside `data`**, not in `meta`: list responses are
  `data: {data: [...], pagination: {limit, offset, total, hasMore}}`.
  Pagination hints are derived from `data.pagination`, not `meta.has_more`.
- **Field names are mixed-case** as emitted by Rose (`executionType`,
  `repo_full_name`); `--json` passes them through unchanged.

Review, fix, and instrumentation triggers are stable public automation
surfaces. The customer-specific Delivery Hero migration remains deliberately
excluded from the public CLI and public OpenAPI.

---

### 3.26 `ollygarden rose findings summary`

```
ollygarden rose findings summary
```

Org-wide rollup of active findings: total plus counts faceted by severity
(`critical`, `high`, `medium`, `low`, `suggestion`) and category
(`Sensitive Data`, `Coverage & Correctness`, `Volume`, `Governance`,
`Custom`, plus a synthetic `Uncategorized`).

| API | `GET /api/v1/rose/findings/summary` |
|---|---|

---

### 3.27 `ollygarden rose findings list`

```
ollygarden rose findings list [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--severity` | string | | no | Comma-separated: `critical`, `high`, `medium`, `low`, `suggestion` |
| `--category` | string | | no | Comma-separated, e.g. `"Sensitive Data,Volume"` |
| `--status` | string | `active` | no | `active`, `resolved`, `all` |
| `--execution-id` | UUID | | no | Legacy execution filter; prefer `rose executions findings <execution-id>` |
| `--page` | int | 1 | no | Page number (≥1) |
| `--limit` | int | 50 | no | Results per page (1-100), sent as `page_size` |
| `--dismissed` | string | `false` | no | `false`, `true`, `all` |

The upstream endpoint paginates with `page`/`page_size` (there is no offset),
so this command exposes `--page` instead of `--offset`. The human-mode hint is
`# N more results. Use --page X to see next page.`

| API | `GET /api/v1/rose/findings?page=&page_size=&status=&severity=&category=&executionId=&dismissed=` |
|---|---|

---

### 3.28 `ollygarden rose findings get`

```
ollygarden rose findings get <repository-id> <finding-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `repository-id` | UUID | **yes** | Repository the finding belongs to |
| `finding-id` | string | **yes** | Finding ID (`otel-<12 hex>`) |

There is no per-finding API endpoint; full finding detail (summary, why, fix,
locations) is only embedded in the repository detail response. The CLI fetches
the repository and extracts the finding client-side; `--json` prints just that
finding wrapped in the standard `{data, meta}` envelope. A finding ID absent
from the repository exits 4 with code `FINDING_NOT_FOUND`.

| API | `GET /api/v1/rose/repositories/{repository_id}` |
|---|---|

---

### 3.28a `ollygarden rose findings dismiss` / `restore`

```console
ollygarden rose findings dismiss <repository-id> <finding-id> [--reason <text>]
ollygarden rose findings restore <repository-id> <finding-id>
```

Both IDs are validated before network I/O. `repository-id` is a UUID and
`finding-id` has the form `otel-<12 hex>`. The optional dismissal reason is at
most 1000 characters. Omitting `--reason` omits `dismissed_reason` from the
request; restore sends only `{"dismissed":false}`, which clears the stored
reason and timestamp. Dismissal is reversible and does not prompt.

| API | `PATCH /api/v1/rose/repositories/{repository_id}/findings/{finding_id}` |
|---|---|

---

### 3.29 `ollygarden rose repositories list`

```
ollygarden rose repositories list
```

Human mode flattens the installation nesting to one row per repository
(installation metadata remains available via `--json`). The endpoint does not
paginate meaningfully (single installation page), so no pagination flags.

| API | `GET /api/v1/rose/repositories` |
|---|---|

---

### 3.30 `ollygarden rose repositories get`

```
ollygarden rose repositories get <repository-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `repository-id` | UUID | **yes** | Repository ID |

Shows repository state, instrumentation metadata, and the active findings
table.

| API | `GET /api/v1/rose/repositories/{repository_id}` |
|---|---|

---

### 3.30a `ollygarden rose repositories activate` / `deactivate`

```console
ollygarden rose repositories activate <repository-id>
ollygarden rose repositories deactivate <repository-id> [--confirm]
```

Activation sends `{"is_active":true}` and may fail when the organization's
repository limit or plan does not permit another active repository.
Deactivation sends `{"is_active":false}` and uses the destructive-operation
confirmation rules in §7. Successful human output reports the resulting state
and active repository count/limit, including idempotent no-op responses.
An unlimited plan reports the limit as `unlimited` in human output.

| API | `PATCH /api/v1/rose/repositories/{repository_id}` |
|---|---|

---

### 3.31 `ollygarden rose executions review`

```
ollygarden rose executions review <repository-id>
```

Schedules a review and prints its status, execution ID when one was created,
and message. `cooldown`, `already_running`, and `unchanged` are successful
HTTP 200 outcomes, not CLI errors.

| API | `POST /api/v1/rose/codebase/review/execute` |
|---|---|

---

### 3.32 `ollygarden rose executions fix`

```
ollygarden rose executions fix <repository-id> --finding-id <finding-id> [--finding-id <finding-id>...] [--issue-number N]
```

`--finding-id` is repeatable and required 1-10 times. Finding IDs must match
`otel-<12 hex>`; `--issue-number`, when supplied, must be positive.
`already_pending` is a successful HTTP 200 outcome.

| API | `POST /api/v1/rose/codebase/fix/execute` |
|---|---|

---

### 3.33 `ollygarden rose executions instrument`

```
ollygarden rose executions instrument <repository-id> [--type minimum|general]
```

`--type` defaults to `minimum`. `already_running`, `cooldown`,
`already_instrumented`, and `not_implemented` are successful HTTP 200 outcomes.

| API | `POST /api/v1/rose/codebase/instrumentation/execute` |
|---|---|

---

### 3.34 `ollygarden rose executions list`

```
ollygarden rose executions list [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--limit` | int | 50 | no | Max items (1-100) |
| `--offset` | int | 0 | no | Pagination offset |
| `--status` | string | | no | `pending`, `running`, `completed`, `failed` |
| `--repository-id` | UUID | | no | Filter by repository |
| `--type` | string | | no | Comma-separated: `review`, `fix`, `instrumentation`, `deliveryhero-migrate-execute` |

| API | `GET /api/v1/rose/executions?limit=&offset=&status=&repositoryId=&executionType=` |
|---|---|

---

### 3.35 `ollygarden rose executions get`

```
ollygarden rose executions get <execution-id>
```

| Arg | Type | Required | Description |
|---|---|---|---|
| `execution-id` | UUID | **yes** | Execution ID |

Shows the execution summary plus its phase table. The event timeline and
agent activity are available via `--json`.

| API | `GET /api/v1/rose/executions/{execution_id}` |
|---|---|

---

### 3.36 `ollygarden rose executions agent-events`

```
ollygarden rose executions agent-events <execution-id> [flags]
```

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `execution-id` | UUID | | **yes** | Execution ID |
| `--after-seq` | int64 | -1 | no | Return events whose `seq` is strictly greater than this cursor (≥-1) |
| `--limit` | int | 500 | no | Maximum events to return (1-500) |

Human mode prints the sequence-ordered event timeline. An empty timeline prints
only the table header. For polling, pass the prior JSON response's `latestSeq`
as `--after-seq`; sessions are repeated on every response and `latestSeq` is
`null` when no events are returned.

| API | `GET /api/v1/rose/executions/{execution_id}/agent-events?afterSeq=&limit=` |
|---|---|

---

### 3.37 `ollygarden rose executions findings`

```
ollygarden rose executions findings <execution-id> [flags]
```

| Arg/Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `execution-id` | UUID | | **yes** | Execution ID |
| `--status` | string | `all` | no | `active`, `resolved`, `all` |
| `--dismissed` | string | `false` | no | `false`, `true`, `all` |
| `--page` | int | 1 | no | Page number (≥1) |
| `--limit` | int | 50 | no | Results per page (1-100), sent as `page_size` |

This is the canonical per-run findings command and includes resolved findings
by default. The older `rose findings list --execution-id <execution-id>` form
remains supported without a runtime deprecation warning for script compatibility.

| API | `GET /api/v1/rose/codebase/findings?executionId=&status=&dismissed=&page=&page_size=` |
|---|---|

---

### 3.38 `ollygarden update`

```
ollygarden update [flags]
```

| Flag | Type | Default | Required | Description |
|---|---|---|---|---|
| `--force` | bool | `false` | no | Reinstall the latest stable release when it is already current. |

Checks the latest stable GitHub release and exits successfully without making
changes when the running version is current or newer. When an update is
available, the command downloads the archive for the running OS and
architecture, verifies it against the release's `checksums.txt`, runs the
staged binary to verify its version, and then replaces the current executable.

The command supports Linux, macOS, and Windows on amd64 and arm64. It does not
require OllyGarden API credentials. Package-manager installations exposed
through a symlink must be upgraded with that package manager. Development
builds reporting version `dev` cannot self-update.

Human progress is written to stderr. JSON mode returns
`{data:{current_version,latest_version,executable,updated,forced,current_is_newer},meta}`
and suppresses human progress. `--quiet` suppresses successful output unless
`--json` is also set. Failures use exit code `1` and JSON error code
`UPDATE_FAILED`.

### Passive update notice

Every eligible interactive command starts one latest-release check concurrently
with normal command work. After a successful command, a completed check that
found a newer stable version prints this notice to stderr:

```text
Update Available
New version v0.3.0 is available. Run `ollygarden update`.

Changelog: https://github.com/ollygarden/ollygarden-cli/releases/tag/v0.3.0
```

The check has no cache and runs on every eligible invocation, matching Pi's
passive-check behavior. Network, HTTP, timeout, and malformed-response failures
are silent. The CLI waits at most 250 ms after successful command completion
for the concurrent check; a slow check never fails the command.

The check and notice are suppressed for `--json`, `--quiet`, non-TTY stdout,
help, `version`, `completion`, `update`, and development builds reporting
version `dev`. There is no update-check opt-out environment variable.

## 4. I/O Contract

| Rule | Behavior |
|---|---|
| **Human mode** (default, TTY) | Formatted tables for lists, key-value pairs for single resources. Colors when `NO_COLOR` is not set. |
| **`--json`** | Prints the full API response envelope (`{data, meta, links}`) to stdout. No colors, no table formatting. |
| **`--quiet`** | Suppress informational messages on stderr. On success: exit 0 with no output (unless `--json`). |
| **stdout** | Data output only (tables or JSON). |
| **stderr** | Diagnostics, errors, progress messages, confirmation prompts. |
| **TTY detection** | Auto-detect via `isatty(stdout)`. Non-TTY disables colors and table truncation. Prompts only when stdin is TTY. |
| **`NO_COLOR`** | Respected. When set, disable all ANSI color codes regardless of TTY. |
| **Pagination hint** | When `meta.has_more` is true in human mode, print `# N more results. Use --offset X to see next page.` on stderr. Rose lists read `data.pagination` instead (see §3.25); `rose findings list` hints with `--page`. |

## 5. Exit Codes

| Exit Code | Meaning | When |
|---|---|---|
| `0` | Success | Command completed successfully |
| `1` | General error | Unclassified failures, internal errors |
| `2` | Usage error | Bad flags, missing required args, invalid parameter values |
| `3` | Auth error | Missing/invalid/expired API key |
| `4` | Not found | Resource not found (404) |
| `5` | Rate limited | `RATE_LIMIT_EXCEEDED` (60 req/min per key) |
| `6` | Server error | API returned 5xx |
| `7` | config | Local config file unreadable, malformed, or unwriteable |

### API Error Code Mapping

| API Error Code | HTTP Status | Exit Code |
|---|---|---|
| `INVALID_API_KEY` | 401 | 3 |
| `INVALID_PARAMETERS` | 400 | 2 |
| `MISSING_PARAMETER` | 400 | 2 |
| `INVALID_REQUEST` | 400 | 2 |
| `SERVICE_NOT_FOUND` | 404 | 4 |
| `INSIGHT_NOT_FOUND` | 404 | 4 |
| `WEBHOOK_NOT_FOUND` | 404 | 4 |
| `API_KEY_NOT_FOUND` | 404 | 4 |
| `DELIVERY_NOT_FOUND` | 404 | 4 |
| `RATE_LIMIT_EXCEEDED` | 429 | 5 |
| `DATABASE_ERROR` | 500 | 6 |
| `INTERNAL_ERROR` | 500 | 6 |
| `UPSTREAM_ERROR` | 502 | 6 |
| `SERVICE_UNAVAILABLE` | 503 | 6 |

### Error Output

**Human mode** (stderr):
```
Error: <human message>
```

**`--json` mode** (stderr):
```json
{"error":{"code":"SERVICE_NOT_FOUND","message":"Service not found"},"meta":{"timestamp":"...","trace_id":"..."}}
```

Missing API key (exit 3):
```
Error: OLLYGARDEN_API_KEY not set. Export it: export OLLYGARDEN_API_KEY=og_sk_...
```

### CLI-emitted error codes

These appear in JSON-mode error envelopes (`error.code`) for failures the CLI surfaces directly. Most are detected before any HTTP call (e.g. `NO_CREDENTIALS`, `INVALID_TOKEN_FORMAT`); `TOKEN_REJECTED` is emitted after `/organization` returns 401.

| Code | Exit | When |
|---|---|---|
| `NO_CREDENTIALS`        | 3 | No env var, no flag, no current-context |
| `INVALID_TOKEN_FORMAT`  | 2 | Token shape check failed |
| `TOKEN_REJECTED`        | 3 | `/organization` returned 401 |
| `CONTEXT_NOT_FOUND`     | 4 | A flag/env named a context that isn't in the file |
| `CONFIG_UNREADABLE`     | 7 | Config file exists but can't be read or parsed |
| `CONFIG_WRITE_FAILED`   | 7 | Atomic-rename or temp-file write failed |
| `TOKEN_FILE_NOT_FOUND`  | 2 | `--token-file PATH` doesn't exist or isn't readable |
| `CONFIRM_REQUIRED`      | 2 | `auth logout --all` in non-TTY without `--confirm` |
| `FINDING_NOT_FOUND`     | 4 | `rose findings get` — finding ID not present in the repository |
| `API_KEY_REVOKE_FAILED` | 1 | Revocation lookup or request failed locally, or the key list kept changing |
| `HTTP_ERROR` | HTTP-derived | API key revocation received an HTTP error without a usable API error envelope |
| `UPDATE_FAILED`         | 1 | CLI release discovery, verification, or executable replacement failed |

## 6. Credential Storage

Credentials are stored in a YAML file at `os.UserConfigDir()/ollygarden/config.yaml` with mode `0600`. Override the path with the `OLLYGARDEN_CONFIG` environment variable.

### File schema

```yaml
version: 1
current-context: prod
contexts:
  prod:
    api-url: https://api.ollygarden.cloud
    api-key: og_sk_xxxxxx_<32 hex>
  internal:
    api-url: https://api.internal.ollygarden.cloud
    api-key: og_sk_xxxxxx_<32 hex>
```

Writes are atomic (`config.yaml.tmp` → `fsync` → `rename`). When the last context is removed via `auth logout`, the file is deleted entirely.

### Resolution precedence

**API key:** `OLLYGARDEN_API_KEY` env > `--context NAME` > `OLLYGARDEN_CONTEXT` > `current-context` > error (`NO_CREDENTIALS`).

**API URL:** `--api-url` flag > `OLLYGARDEN_API_URL` env > selected context's `api-url` > built-in default `https://api.ollygarden.cloud`.

API key and API URL resolve independently — `--api-url=internal --context=prod` is allowed.

## 7. Safety Rules for Destructive Operations

`api-keys revoke`, `webhooks delete`, and `rose repositories deactivate`
require destructive-operation confirmation. Finding dismissal is reversible
through `findings restore`, so it does not require confirmation.

| Rule | Implementation |
|---|---|
| **Interactive confirmation** | Prompt when stdin is a TTY. Default is No. |
| **`--confirm` flag** | Bypasses the interactive prompt. Required for non-interactive/scripted use. |
| **Non-TTY without `--confirm`** | Exit code `2` before network I/O. |
| **`--quiet` interaction** | `--quiet` does not suppress the confirmation prompt. |

Webhook deletion uses the prompt `Delete webhook "<name>" (id: <id>)? [y/N]:`.
The non-interactive error is `Error: --confirm required for non-interactive webhook deletion`.

API key revocation uses the prompt
`Revoke API key "<description>" (preview: <preview>, id: <id>)? [y/N]:`.
Non-interactive revocation without `--confirm` fails with exit code 2 before
network I/O.

Repository deactivation uses the prompt
`Deactivate repository (id: <id>)? [y/N]:` and non-interactive invocations
without `--confirm` fail with exit code 2 before network I/O.

## 8. Config / Env Rules

```
Flag value  >  Environment variable  >  Built-in default
```

| Setting | Flag | Env Var | Default |
|---|---|---|---|
| API key | *(none)* | `OLLYGARDEN_API_KEY` | *(required)* |
| API URL | `--api-url` | `OLLYGARDEN_API_URL` | `https://api.ollygarden.cloud` |
| GitHub token | *(none)* | `GITHUB_TOKEN` | *(none)* — optional; raises GitHub API limits for explicit self-update discovery |

No config file for secrets (by design).

No OllyGarden config setting controls updates. `GITHUB_TOKEN`, when set, is
sent only to the `ollygarden update` command's GitHub API discovery request,
never to the passive check or release asset download hosts.

## 9. Examples

```bash
# List the 10 services with the most telemetry over the last 168 complete UTC hours
ollygarden analytics services --period 7d --limit 10

# Organization log volume for the last 24 hours
ollygarden analytics log-volume --period 24h

# One service's weekly log-volume breakdown as the complete API envelope
ollygarden services log-volume 550e8400-e29b-41d4-a716-446655440000 --period 7d --json
```

```bash
# 1. Check org tier and instrumentation score
ollygarden organization

# 2. List first 10 services
ollygarden services list --limit 10

# 2b. List, create, and revoke API keys
ollygarden api-keys list
ollygarden api-keys create --description "CI telemetry"
ollygarden api-keys revoke d4e5f6a7-8901-2345-6789-abcdef012345 --confirm

# 3. Search services in production, output as JSON
ollygarden services search payment --environment production --json

# 4. Get a specific service and pipe to jq for score
ollygarden services get 550e8400-e29b-41d4-a716-446655440000 --json | jq '.data.instrumentation_score.score'

# 5. List critical active insights from the last 7 days
ollygarden insights list --status active --insight-type missing-service-name --impact Critical --date-from 2026-02-12T00:00:00Z --sort -detected_ts

# 6. Get insight details and extract remediation instructions
ollygarden insights get a1b2c3d4-5678-90ab-cdef-111111111111 --json | jq '.data.insight_type.remediation_instructions'

# 6b. Get AI-generated summary for an insight
ollygarden insights summary a1b2c3d4-5678-90ab-cdef-111111111111

# 7. Create a webhook (disabled by default), test it, then enable
ollygarden webhooks create \
  --name "PagerDuty Prod Critical" \
  --url "https://events.pagerduty.com/integration/abc/enqueue" \
  --min-severity Critical \
  --environment production
ollygarden webhooks test <id>
ollygarden webhooks update <id> --enabled

# 8. Delete a webhook non-interactively (scripted)
ollygarden webhooks delete d4e5f6a7-8901-2345-6789-abcdef012345 --confirm

# 9. Check recent deliveries
ollygarden webhooks deliveries list <id> --limit 5

# 10. List all services grouped, sorted by name, extract names with jq
ollygarden services grouped --sort name-asc --json | jq '.data[].name'

# 10b. Find low-scoring production service identities with active insights
ollygarden services grouped --view service --environment production --max-score 50 --has-insight-type missing-service-name --sort score --order asc

# 11. Rose: findings overview, then drill into the critical ones
ollygarden rose findings summary
ollygarden rose findings list --severity critical,high --dismissed false

# 12. Rose: full detail for one finding (repository ID from the list output)
ollygarden rose findings get ddca7297-a16f-4ac4-bd31-d20c90f3cdaa otel-6576685e6e1f
ollygarden rose findings dismiss ddca7297-a16f-4ac4-bd31-d20c90f3cdaa otel-6576685e6e1f --reason "Accepted risk"
ollygarden rose findings restore ddca7297-a16f-4ac4-bd31-d20c90f3cdaa otel-6576685e6e1f

# 12b. Activate or explicitly deactivate repository analysis
ollygarden rose repositories activate ddca7297-a16f-4ac4-bd31-d20c90f3cdaa
ollygarden rose repositories deactivate ddca7297-a16f-4ac4-bd31-d20c90f3cdaa --confirm

# 13. Rose: recent failed executions for a repository
ollygarden rose executions list --status failed --repository-id ddca7297-a16f-4ac4-bd31-d20c90f3cdaa --limit 10

# 14. Rose: inspect and poll one execution
ollygarden rose executions findings 11111111-1111-1111-1111-111111111111
ollygarden rose executions agent-events 11111111-1111-1111-1111-111111111111 --after-seq 42
ollygarden rose executions review 22222222-2222-2222-2222-222222222222
ollygarden rose executions fix 22222222-2222-2222-2222-222222222222 --finding-id otel-3f9a1c2b7d4e
ollygarden rose executions instrument 22222222-2222-2222-2222-222222222222 --type minimum

# 15. Install the latest stable CLI release when one is available
ollygarden update

# 16. Read the latest automation-safe Magnolia widgets
ollygarden analytics summary
ollygarden analytics traces --json | jq '.data'
```

## 10. Implementation Notes

- **Language**: Go with Cobra
- **API base path**: `/api/v1` by default; Magnolia widget commands explicitly select `/api/v3`
- **Auth token format**: `og_sk_{6char}_{32hex}`
- **Rate limit**: 60 req/min per key
- **Response envelope**: `{data, meta{timestamp, total, has_more, trace_id}, links}`
- **Error envelope**: `{error{code, message, details}, meta{timestamp, trace_id}}`
- **Types**: API response types are currently hand-defined inline in each command file. Future: generate from `https://api.ollygarden.cloud/openapi.json` via `oapi-codegen`.
