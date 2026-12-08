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

`server.json` describes the server for the [official MCP Registry](https://registry.modelcontextprotocol.io). The Registry holds metadata only: it points at the container image `ghcr.io/disbug-io/disbug-cli:<version>`, built from the `Dockerfile` in this repo, and checks that the image carries the label `io.modelcontextprotocol.server.name="io.github.disbug-io/disbug"`.

For each release that should appear in the Registry:

1. Set `version` and the image tag in `server.json` to the released version, without the `v`.
2. Build and push the public image:

   ```bash
   docker buildx build --platform linux/amd64,linux/arm64 \
     --build-arg VERSION=vX.Y.Z \
     -t ghcr.io/disbug-io/disbug-cli:X.Y.Z --push .
   ```

3. Publish the metadata with [`mcp-publisher`](https://github.com/modelcontextprotocol/registry/releases):

   ```bash
   mcp-publisher validate
   mcp-publisher login github --token <token>
   mcp-publisher publish
   ```

The `io.github.disbug-io/*` name needs proof of an organization Owner role. The interactive `mcp-publisher login github` cannot provide it, so use a personal access token from an Owner with the `read:org` scope, or publish from GitHub Actions with `mcp-publisher login github-oidc`.
