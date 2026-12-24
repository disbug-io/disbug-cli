# Changelog

All notable changes to this project will be documented in this file.

Each version's section below is used as its GitHub release notes. Before tagging `vX.Y.Z`, move the `[Unreleased]` entries under a new `## [X.Y.Z] - YYYY-MM-DD` heading. The release workflow stops if that section is missing.

## [Unreleased]

## [0.5.0] - 2026-12-24

### Added
- Download recordings with `disbug video download` or the MCP `download_video` tool. Both support recording pins and legacy pin or session video. MCP also returns a playback link.
- See available recordings in session and pin details, pin search, expanded session lists, and watch output.

### Changed
- The CLI and MCP docs show how to inspect previously saved Disbug report JSON files.

### Security
- Builds now use Go 1.26.12, which includes standard-library security fixes.

## [0.4.3] - 2026-11-16

### Fixed
- Profiles saved by v0.4.0 and earlier still pointed at `https://disbug.io`, so every command failed with "not found" after the API moved to `https://app.disbug.io`. The CLI and MCP server now use `https://app.disbug.io` for those profiles and update the saved file (kept at mode 0600), printing one note on stderr

### Security
- Builds now use Go 1.26.11, pinned with a `toolchain` line in `go.mod`. v0.4.2 was built with Go 1.25.0, which has known standard-library vulnerabilities. CI and the release build fail if a different Go is used, and CI now runs govulncheck

### Changed
- Updated dependencies: kong 1.17.0, MCP Go SDK 1.8.0, oapi-codegen runtime 1.8.0, kin-openapi 0.153.0, testify 1.12.1, golang.org/x/sys 0.44.0

## [0.4.2] - 2026-11-09

### Fixed
- `disbug watch` no longer exits on a project's seeded "Sample Bug Report" (session number 0). It skips the sample, and any session without a full report identity, with one stderr line, then keeps watching

## [0.4.1] - 2026-10-01

### Changed
- The default API and sign-in address is now `https://app.disbug.io` instead of `https://disbug.io`, across the CLI, MCP server, onboarding and login. Billing links, the Homebrew and Scoop homepage and the OpenAPI schema URL moved too

## [0.4.0] - 2026-09-17

### Added
- `disbug onboard`: one guided Developer setup. It signs you in through the browser (or `--manual` paste-back), swaps the short-lived onboarding credential for a persistent default Developer agent, picks the team's default project and configures the chosen coding agent (`--agent codex|claude-code|cursor`). `--force` replaces an existing profile
- `disbug onboard --status` and `--wait-for extension_installed|first_report_captured` print onboarding progress as JSON
- Onboarding shows the Chrome Web Store link without opening it, and the local extension authorization link only for local backends

### Changed
- Homebrew caveats, the Scoop post-install message and the root help now point to `disbug onboard`

## [0.3.0] - 2026-08-25

### Added
- Attachment filenames and IDs in CLI and MCP session/pin results
- CLI and MCP attachment downloads that return file contents directly to agents
- Explicit session and pin status updates with optional agent activity notes

## [0.2.0] - 2026-08-10

### Added
- `disbug configure` for confirmed MCP and managed `using-disbug` skill setup in Codex, Claude Code, and Cursor
- `disbug doctor` reports the health of each agent integration
- MCP server workflow instructions for MCP-only agents
- Guided follow-up messages from package installation to login, login to configure, and configure to doctor
- Best-effort update check that nudges to `brew upgrade disbug` / `scoop update disbug` when a newer release exists (stderr only, cached 24h, skipped for `mcp`/`completion`/`version`, opt out with `DISBUG_NO_UPDATE_CHECK=1`)

### Fixed
- `disbug configure` reports which changes succeeded and which failed, and restores the Codex or Claude configuration if replacing an MCP registration fails, so a machine is never left half configured without saying so
- `disbug doctor` accepts the documented manual setups that run a bare `disbug` command from `PATH`

## [0.1.0] - 2026-07-17

### Added
- CLI: `login`, `logout`, `whoami`, `doctor`, `sessions`, `session`, `pin`, `pins`, `search`, `watch`, `inspect`, `mcp`, `version`, `completion`
- MCP server with cloud read tools plus path-based `inspect_local_report`
- Multi-profile support via `--profile <name>` and `DISBUG_PROFILE` env
- Token storage at `<UserConfigDir>/disbug/<profile>.json` (0o600)
- Bulk pin syntax: `disbug pins 'https://app.disbug.io/acme/projects/2/sessions/5/?pin=1&fields=console' 'https://app.disbug.io/acme/projects/2/sessions/5/?pin=2&fields=network,events'`
- `disbug login --manual` paste-back flow for headless environments
- GoReleaser-built binaries for darwin/linux/windows x amd64/arm64
- Homebrew tap (installable as `disbug-io/tap`) and Scoop bucket (`disbug-io/scoop-bucket`)
