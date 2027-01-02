# Changelog

All notable changes to the ollygarden CLI are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
This project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

GoReleaser also appends commit-based release notes to each GitHub Release. This
file records the curated, human-readable summary.

## [Unreleased]

### Added
- `analytics services` accepts `--period-start`, `--period-end` and `--service-name`, and prints the organization total.
- PowerShell installer for checksum-verified Windows setup and user `Path` configuration.
- `update` command for checksum-verified self-updates from stable GitHub releases on macOS, Linux, and Windows, plus a passive interactive update notice.

### Changed
- Every command exits 2, not 1, when it rejects its input before calling the API: an invalid flag value, an unknown flag, a missing required flag, or the wrong number of arguments.
- Invalid boolean and integer flag values report `must be true or false` or `must be an integer` instead of a Go parsing error, for example `invalid argument "abc" for "--limit" flag: must be an integer`.
- `--help` shows boolean flags as `--json[=true|false]`, and the flag column is wider to fit. How flags are parsed is unchanged.
- An API error that rejects a parameter shows the API's reason after the message, for example `Error: Invalid limit parameter: limit must not exceed 100`.
- `webhooks test` shows why a test delivery got no response (`Error: blocked_destination`, `timeout`, `tls_error`, or `connection_failed`) with a one-line hint, and no longer prints the `Response Body` row the API stopped returning.
- With `--json`, errors about credentials, contexts, and the config file, such as `NO_CREDENTIALS`, are printed to stderr as the `{error, meta}` envelope, not as plain text.

## [0.1.0] - 2026-04-21

Initial public release.

### Added
- `organization` command: show org tier, features, and score.
- `services` commands: `list`, `get`, `grouped`, `search`, `versions`, `insights`.
- `insights` commands: `list`, `get`, `summary`.
- `analytics services` command: per-service analytics.
- `webhooks` commands: `list`, `get`, `create`, `update`, `delete`, `test`, plus `deliveries list` and `deliveries get`.
- `version` command with JSON output, including git commit, build date, and Go runtime.
- Human and `--json` output modes, `--quiet` mode, `NO_COLOR` support.
- `install.sh` for macOS/Linux with checksum verification.
- Cross-platform builds for darwin/linux/windows × amd64/arm64 via GoReleaser.

[Unreleased]: https://github.com/ollygarden/ollygarden-cli/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/ollygarden/ollygarden-cli/releases/tag/v0.1.0
