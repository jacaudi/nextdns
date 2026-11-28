# Workflow & Release Process

This document explains the automated release workflow and how to use this package in downstream projects.

## How the Workflow Works

### CI: `task ci` on every push

`.github/workflows/ci.yaml` runs on every branch push (and on pull requests
from forks). Its `test` stage (`ci-test.yml`) installs the pinned toolchain
and lint tools (`.github/actions/setup`) and runs `task ci` — the same command
you run locally:

| Step | What it checks |
|------|----------------|
| `repo:ci` | actionlint on changed workflows, local `uses:` references, yamllint |
| `go:ci` | `golangci-lint fmt --diff`, `go mod tidy -diff`, `golangci-lint run`, `govulncheck ./...`, `go test -race ./...` |
| `coverage` | tests with a coverage profile; prints per-function and total coverage |

The examples are packages of the main module, so `go:ci` lints them with everything else.

### go-tricorder: `task lint:tricorder` (local only)

`task lint:tricorder` runs golangci-lint with the go-tricorder plugin
(`.custom-gcl.yml`, `.golangci.tricorder.yml`). The plugin is the private
`github.com/jacaudi/go-tricorder` module, so CI does not run it. Without access
it prints a skip and exits 0; `TRICORDER_REQUIRED=1 task lint:tricorder` fails
instead.

The `ci` job is the single aggregate check: it fails unless `test` succeeded,
including when the run is cancelled. Point branch rules at `ci` and nothing
else.

### Releases with release-please

Releases are cut by [release-please](https://github.com/googleapis/release-please)
from **Conventional Commits**:

```
Push to main
    ↓
ci: task ci passes
    ↓
release-please opens or updates the release PR "chore: release X.Y.Z"
(version bump in .github/.release-please-manifest.json + CHANGELOG.md entry)
    ↓
Merge the release PR
    ↓
release-please tags vX.Y.Z and publishes the GitHub Release
    ↓
pkg.go.dev indexes the new version
```

Nothing is released until you merge the release PR, so several changes can
ride in one release. The configuration is `.github/release-please-config.json`; the
last released version is `.github/.release-please-manifest.json`.

### Commit Message Format

Use [Conventional Commits](https://www.conventionalcommits.org/) format:

| Commit Type | Version Bump | Changelog section |
|-------------|--------------|-------------------|
| `fix: ...` | Patch (v0.14.1 → v0.14.2) | Bug Fixes |
| `feat: ...` | Minor (v0.14.1 → v0.15.0) | Features |
| `feat!: ...` or `BREAKING CHANGE:` | Major (v0.14.1 → v1.0.0) | ⚠ BREAKING CHANGES |
| `perf:`, `revert:`, `refactor:` | Patch | Performance Improvements / Reverts / Refactors |
| `deps(renovate): ...` (Renovate) | Patch | Dependencies |
| `docs: ...` | Patch | Documentation |
| `chore: ...` | Patch | Miscellaneous Chores |
| `test:`, `ci:`, `build:`, `style:` | None on their own | Hidden |

`bump-minor-pre-major` is off, so a breaking change while the module is still
v0.x releases v1.0.0. `docs:` and `chore:` are visible sections, so a
`docs:` or `chore:` commit on its own opens a patch release; use `ci:`,
`test:`, `build:` or `style:` for changes that should not release.

Renovate (`.github/renovate.json`) commits and titles its PRs
`deps(renovate): upgrading <package> from <old_version> to <new_version>`, on
a `renovate/` branch with the `type/renovate` label, so each dependency
update lands in the changelog's Dependencies section and cuts a patch
release. A grouped update (`GitHub Actions`, `go-toolchain`) moves several
packages from different versions, so its title names the group,
`deps(renovate): upgrading GitHub Actions`, and the PR body lists each
package's old and new version.

**Examples:**
```bash
# Patch release
git commit -m "fix: correct request timeout handling"

# Minor release
git commit -m "feat: add logs endpoint support"

# Major release
git commit -m "feat!: redesign client authentication

BREAKING CHANGE: NewClient now requires context parameter"
```

### Required GitHub Secrets

The release stage authenticates as a GitHub App, because a pull request opened
with `GITHUB_TOKEN` triggers no workflow — the release PR would never get a
`ci` check:

1. Create a GitHub App with `contents: write`, `issues: write`, and `pull-requests: write` permissions
2. Add these secrets to your repository:
   - `APP_ID` - GitHub App ID
   - `APP_PRIVATE_KEY` - GitHub App private key (PEM format)

## Using This Package in Downstream Projects

### Installation

```bash
# Get the latest version
go get github.com/jacaudi/nextdns@latest

# Get a specific version
go get github.com/jacaudi/nextdns@v1.2.3
```

### In your go.mod

After running `go get`, your `go.mod` will include:

```go
module github.com/yourorg/yourproject

go 1.27.0

require (
    github.com/jacaudi/nextdns v1.2.3
)
```

### Import in your code

```go
package main

import (
    "context"
    "log"

    "github.com/jacaudi/nextdns"
)

func main() {
    client, err := nextdns.New(nextdns.Secret("your-api-key"))
    if err != nil {
        log.Fatal(err)
    }

    profiles, err := client.Profiles.List(context.Background(), &nextdns.ListProfileRequest{})
    if err != nil {
        log.Fatal(err)
    }

    log.Printf("Found %d profiles", len(profiles.Profiles))
}
```

### Version Selection

Go modules use **Minimal Version Selection (MVS)**:

- `@latest` - highest tagged version (excluding pre-releases)
- `@v1.2.3` - specific version
- `@v1` - highest v1.x.x version
- `@v1.2` - highest v1.2.x version
- `@main` - latest commit on main (not recommended for production)

### Updating the dependency

```bash
# Update to latest version
go get -u github.com/jacaudi/nextdns

# Update to a specific version
go get github.com/jacaudi/nextdns@v1.2.3
```

## Workflow Behavior

### On Feature Branch Push

```
Push to feature-branch → ci (task ci) ✓
```

### On Pull Request

```
Same-repo PR → the branch push run reports ci
Fork PR      → ci runs task ci with a read-only token, no secrets
```

### On Main Branch Push

```
Merge to main → ci (task ci) → release-please updates the release PR
Merge the release PR → ci → release-please tags vX.Y.Z + GitHub Release ✓
```

## Viewing Releases

- **GitHub Releases**: https://github.com/jacaudi/nextdns-go/releases
- **pkg.go.dev**: https://pkg.go.dev/github.com/jacaudi/nextdns (auto-indexed)
- **Tags**: https://github.com/jacaudi/nextdns-go/tags

## Troubleshooting

### "No release PR opened"

release-please found no commits since the last release that bump the version
(only hidden types: `ci:`, `test:`, `build:`, `style:`). Check:
- Are you using conventional commit format?
- Were these commits already released?

### "The release PR has no ci check"

The release stage ran with `GITHUB_TOKEN` instead of the App token, which
happens when `APP_ID`/`APP_PRIVATE_KEY` are missing. Add the App secrets and
push again.

### Downstream package not updating

```bash
# Clear module cache and retry
go clean -modcache
go get -u github.com/jacaudi/nextdns@latest
```

## Development Workflow

1. **Create feature branch**
   ```bash
   git checkout -b feat/new-endpoint
   ```

2. **Make changes, run `task ci`, and commit** (using conventional commits)
   ```bash
   task ci
   git add .
   git commit -m "feat: add new endpoint for analytics"
   ```

3. **Push and create PR**
   ```bash
   git push origin feat/new-endpoint
   # Open PR on GitHub
   ```

4. **Merge to main** (after review)
   - `task ci` runs automatically
   - release-please adds the change to the open release PR
   - Merging the release PR tags the version and publishes the GitHub Release
   - pkg.go.dev indexes new version (~10 minutes)

5. **Use in downstream project**
   ```bash
   go get -u github.com/jacaudi/nextdns@latest
   ```
