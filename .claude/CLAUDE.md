# nextdns-go — Agent Notes

This is the public Go SDK for the NextDNS API.

## Layout

- `nextdns/` — the single domain package. SDK code, types, services.
- `examples/` — one runnable example per major feature, each with its own `go.mod`.
- `docs/` — published documentation (`migrating.md`, `workflow.md`).
- `docs/plans/` — design and implementation plans (gitignored).
- `docs/review/` — review notes (gitignored).
- `docs/prompts/` — session handoff artifacts (gitignored).

## Build / test

```bash
task ci                 # everything CI runs; run before pushing
go test ./...           # unit tests
golangci-lint run ./... # lint
```

The repo uses [Task](https://taskfile.dev) (`brew install go-task`). `taskfile.yml` plus `.taskfiles/` (`repo.yml`, `go.yml`) is the CI contract: `.github/workflows/ci.yaml` runs `task ci` and nothing else, and `ci` is the one aggregate check. Other targets: `task test`, `task lint`, `task build`, `task examples`, `task coverage`, `task tparse`. Run `task --list` to see every target. `task ci` needs golangci-lint, govulncheck, actionlint and yamllint on PATH; `.github/actions/setup/action.yml` pins the versions CI uses.

## Releases

release-please (`.github/release-please-config.json`, `.github/.release-please-manifest.json`) keeps a release PR titled `chore: release X.Y.Z` open on `main`; merging it tags `vX.Y.Z` and publishes the GitHub Release. Versions come from Conventional Commits; `docs:` and `chore:` are visible changelog sections, so either one alone opens a patch release (`ci:`, `test:`, `build:`, `style:` stay hidden and release nothing); Renovate commits and PR titles read `deps(renovate): upgrading <package> from <old> to <new>` (groups: `deps(renovate): upgrading <group>`), on `renovate/` branches labelled `type/renovate`, so they land in the changelog's Dependencies section. Never set `release-as` in the config. See `docs/workflow.md`.

## Gotchas

- **`Profile` (detail) vs `ProfileSummary` (list-item)** are two distinct types. The list endpoint returns `[]*ProfileSummary`; `Get` returns `*Profile`.
- **`Secret` type wraps the API key.** Use `.Expose()` only at the HTTP boundary.
- **`Logs.Stream` uses `iter.Seq2`** (Go 1.23+ range-over-func). It clones the HTTP client to set `Timeout: 0` because SSE connections are long-lived.
- **Service constructors return interfaces** (`ProfilesService`, etc.), not the unexported struct.
- **Strong-typed enums:** `LogStatus`, `SortOrder`, `DestinationType`, `DNSProtocol`, `LogRetention`. Don't use string literals where these apply — the compiler will catch typos.
- **Analytics families:** 11 total (status, domains, queryTypes, reasons, ips, dnssec, encryption, ipVersions, protocols, destinations, devices), each with a `;series` variant. The `dnssec`/`encryption`/`ipVersions`/`protocols` families have typed response structs because their data shapes differ from the generic `id`/`name`/`queries`.

## Reference

- Go standards: `~/.config/reference/go-standards.md`
- NextDNS public docs: https://nextdns.github.io/api/
- Design: `docs/plans/2026-05-25-standards-alignment-and-coverage-design.md`
- Implementation plan: `docs/plans/2026-05-25-standards-alignment-and-coverage-implementation.md`
