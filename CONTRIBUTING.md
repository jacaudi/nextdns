# Contributing

Thanks for your interest in improving `github.com/jacaudi/nextdns`! This is a short pointer to the conventions already documented in the repo.

## Development workflow

The full workflow and release process — branching, conventional commits, automatic versioning, and downstream usage — is documented in **[docs/workflow.md](docs/workflow.md)**. Start there.

Common tasks are wired into [`taskfile.yml`](taskfile.yml) (install [Task](https://taskfile.dev), or `brew install go-task`; run `task --list` for the full set):

```bash
task ci              # everything CI runs: workflow lint, fmt/tidy drift, golangci-lint, govulncheck, race tests, coverage
task lint:tricorder  # golangci-lint with the go-tricorder plugin (see below)
task test            # go test ./... -race
task tparse          # race detector + coverage, pretty-printed
task lint            # workflow lint + golangci-lint run (govulncheck runs in task ci)
task vet             # go vet ./...
task tidy            # go mod tidy
task deps            # install local dev tools (govulncheck, tparse)
```

Run `task ci` clean before pushing; it is the same check that must pass on every pull request. Examples are packages of the main module, so `task ci` lints them; run one with `go run ./examples/<name>`.

`task lint:tricorder` needs the private `github.com/jacaudi/go-tricorder` module. Without access it prints a skip and exits 0; set `TRICORDER_REQUIRED=1` to fail instead.

## Commit messages

Releases are automated with release-please, so commits must follow [Conventional Commits](https://www.conventionalcommits.org/):

| Commit Type | Version Bump (from v1.0.0) |
|-------------|--------------|
| `fix:`, `perf:`, `refactor:`, `revert:`, `deps:`, `docs:`, `chore:` | Patch (v1.0.1) |
| `feat:` | Minor (v1.1.0) |
| `feat!:` / `BREAKING CHANGE:` | Major (v2.0.0, needs a `/v2` module path) |
| `test:`, `ci:`, `style:`, `build:` | No release |

See [docs/workflow.md](docs/workflow.md#commit-message-format) for examples.

## Pull requests

1. Create a topic branch (e.g. `feat/new-endpoint`).
2. Make changes and commit using conventional commits. Each commit becomes its own changelog entry, so fold follow-up fixes into the commit they fix before opening the PR.
3. Push and open a PR against `main`; the `ci` check must pass.
4. After merge, release-please adds the change to its release PR. Merging that release PR tags the version, publishes the GitHub Release, and [pkg.go.dev](https://pkg.go.dev/github.com/jacaudi/nextdns) indexes it.

Include tests for behavior changes and keep changes focused.
