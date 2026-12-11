# Release and Package Publishing

Disbug CLI ships as a single binary named `disbug`.

Package names:

- Homebrew formula: `disbug`
- Homebrew tap repo: `disbug-io/homebrew-tap`
- Homebrew install command: `brew install disbug-io/tap/disbug`
- Scoop manifest: `disbug`
- Scoop bucket repo: `disbug-io/scoop-bucket`
- Scoop install commands:

```powershell
scoop bucket add disbug https://github.com/disbug-io/scoop-bucket
scoop install disbug
```

## First-Time Setup

Create or verify these GitHub repositories:

- `github.com/disbug-io/homebrew-tap`
- `github.com/disbug-io/scoop-bucket`

Add these repository secrets to `github.com/disbug-io/disbug-cli`:

- `HOMEBREW_TAP_TOKEN`: token with write access to `disbug-io/homebrew-tap`
- `SCOOP_BUCKET_TOKEN`: token with write access to `disbug-io/scoop-bucket`

## Validate Locally

Run these before tagging a release:

```bash
make ci
go run github.com/goreleaser/goreleaser/v2@v2.15.4 check
go run github.com/goreleaser/goreleaser/v2@v2.15.4 release --snapshot --clean
```

The snapshot command builds local artifacts only. It does not publish packages.

## Publish

1. In `CHANGELOG.md`, move the `[Unreleased]` entries under a new `## [X.Y.Z] - YYYY-MM-DD` heading and merge that to `main`. This section becomes the GitHub release notes. Preview it with:

   ```bash
   ./scripts/release-notes.sh vX.Y.Z
   ```

2. Push a semver tag:

   ```bash
   git tag vX.Y.Z
   git push origin vX.Y.Z
   ```

The `release` workflow stops before building if `CHANGELOG.md` has no section for the tag. Otherwise it builds the GitHub release artifacts, publishes that section as the release notes, and updates the Homebrew formula and Scoop manifest.

You can also rerun a release from GitHub Actions using the manual `workflow_dispatch` input with an existing tag, for example `v0.1.0`. A rerun reads the notes from `CHANGELOG.md` on the branch you start it from (normally `main`). GoReleaser keeps an existing release's notes and only fills them in when they are empty.

## MCP Registry listing

`server.json` describes the server for the [official MCP Registry](https://registry.modelcontextprotocol.io). The Registry holds metadata only. The record has no package: its `websiteUrl` points at the page that explains how to install and connect the CLI, which the Registry accepts in place of a package or a remote endpoint (see [Official Registry requirements](https://github.com/modelcontextprotocol/registry/blob/main/docs/reference/server-json/official-registry-requirements.md)). No container image is needed.

A published version cannot be edited, only followed by a newer one. Read `server.json` twice before publishing.

For each release that should appear in the Registry:

1. Set `version` in `server.json` to the released version, without the `v`, and merge that to `main`.
2. In GitHub Actions, run the `publish-mcp-registry` workflow from `main` with `dry_run` on. It validates `server.json` and publishes nothing.
3. Run it again from `main` with `dry_run` off. It signs in with GitHub Actions OIDC, which proves the `io.github.disbug-io` name without a personal token, and publishes.

The workflow starts by hand only. It never runs on a push or a pull request.

To check the file on your own machine, download [`mcp-publisher`](https://github.com/modelcontextprotocol/registry/releases) and run `mcp-publisher validate`.

## Container image for directory checks

The `Dockerfile` builds an image that starts `disbug mcp`. Some directories, Glama for one, build it to check that the server starts and lists its tools. It is not an install method and no release step pushes it.

## Plugin for plugin directories

`plugin/` is the folder that plugin directories read (Anthropic's directory, Grok Build Directory). It holds two manifests with the same details (`.claude-plugin/plugin.json` and `.cursor-plugin/plugin.json`), the same MCP server entry in `.mcp.json` for Claude and `mcp.json` for Grok, a copy of the `using-disbug` skill, an icon and a README. A directory installs only that folder, so the skill has to be a copy: links and paths that leave the folder are refused.

The plugin runs `disbug mcp` locally over stdio. Its default API is `https://app.disbug.io`; a stored profile `api_url` or `DISBUG_API_URL` changes that destination, and `DISBUG_TOKEN` can override the stored token. When a requested report includes a session replay, the CLI downloads it from the storage URL returned by the configured API and caches it locally. The network request boundary is therefore the configured Disbug API and, for a requested replay, the API-returned storage URL.

- The skill is edited in `internal/configure/assets/using-disbug/SKILL.md`. Copy it over `plugin/skills/using-disbug/SKILL.md` in the same change. `go test ./internal/configure/...` fails when the two files differ.
- Keep `plugin/.mcp.json` and `plugin/mcp.json` byte-for-byte identical. The same test fails if either discovery file is missing, differs, or does not run `disbug mcp`.
- The plugin has its own `version`, apart from the CLI version. Raise it in both manifests whenever anything under `plugin/` changes, or people who installed the plugin keep the old copy.
- Check the folder with `claude plugin validate --strict ./plugin`.
- A directory that lists the plugin follows `main`. A change under `plugin/` that is merged to `main` reaches the listing after that directory's own checks.
