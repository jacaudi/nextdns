# Contributing

Thanks for your interest in improving `nextdns-go`! This is a short pointer to the conventions already documented in the repo.

## Development workflow

The full workflow and release process — branching, conventional commits, automatic versioning, and downstream usage — is documented in **[docs/workflow.md](docs/workflow.md)**. Start there.

Common tasks are wired into [`taskfile.yml`](taskfile.yml) (install [Task](https://taskfile.dev), or `brew install go-task`; run `task --list` for the full set):

```bash
task ci        # everything CI runs: workflow lint, fmt/tidy drift, golangci-lint, govulncheck, race tests, coverage, examples
task test      # go test ./...
task tparse    # race detector + coverage, pretty-printed
task lint      # golangci-lint run + govulncheck
task vet       # go vet ./...
task tidy      # go mod tidy
task deps      # install local dev tools (govulncheck, tparse)
```

Run `task ci` clean before pushing; it is the same check that must pass on every pull request.

## Commit messages

Releases are automated with release-please, so commits must follow [Conventional Commits](https://www.conventionalcommits.org/):

| Commit Type | Version Bump (from v0.x) |
|-------------|--------------|
| `fix:`, `perf:`, `refactor:`, `revert:`, `deps:`, `docs:`, `chore:` | Patch (v0.14.2) |
| `feat:` | Minor (v0.15.0) |
| `feat!:` / `BREAKING CHANGE:` | Major (v1.0.0) |
| `test:`, `ci:`, `style:`, `build:` | No release |

See [docs/workflow.md](docs/workflow.md#commit-message-format) for examples.

## Pull requests

1. Create a topic branch (e.g. `feat/new-endpoint`).
2. Make changes and commit using conventional commits. Each commit becomes its own changelog entry, so fold follow-up fixes into the commit they fix before opening the PR.
3. Push and open a PR against `main`; the `ci` check must pass.
4. After merge, release-please adds the change to its release PR. Merging that release PR tags the version, publishes the GitHub Release, and pkg.go.dev indexes it.

Include tests for behavior changes and keep changes focused.
