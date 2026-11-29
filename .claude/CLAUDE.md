# nextdns — Agent Notes

The public Go SDK for the NextDNS API, module `github.com/jacaudi/nextdns`, GitHub repo `jacaudi/nextdns` (renamed from `jacaudi/nextdns-go`; GitHub redirects the old URL).

## Layout

- Repository root — the single package `nextdns`: SDK code, types, services.
- `examples/` — one runnable `main` package per major feature, in the main module (`go run ./examples/<name>`).
- `docs/` — published documentation (`migrating.md`, `workflow.md`); `docs/designs/` — design docs.
- `docs/plans/`, `docs/review/`, `docs/prompts/` — plans, review notes, handoffs (gitignored).

## Build / test

```bash
task ci                                  # everything CI runs; run before pushing
go test ./...                            # unit tests
task lint:tricorder                      # go-tricorder lint (private module; skips without access)
TRICORDER_REQUIRED=1 task lint:tricorder # fail instead of skipping
```

The repo uses [Task](https://taskfile.dev) (`brew install go-task`). `taskfile.yml` plus `.taskfiles/` (`repo.yml`, `go.yml`) is the CI contract: `.github/workflows/ci.yaml` runs `task ci` and nothing else, and `ci` is the one aggregate check. Other targets: `task test`, `task lint`, `task build`, `task coverage`, `task tparse`. Run `task --list` to see every target. `task ci` needs golangci-lint, govulncheck, actionlint and yamllint on PATH; `.github/actions/setup/action.yml` pins the versions CI uses. `task lint:tricorder` fetches `github.com/jacaudi/go-tricorder` over git; without HTTPS credentials, route it over SSH with `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=url.git@github.com:.insteadOf GIT_CONFIG_VALUE_0=https://github.com/`.

## Releases

release-please (`.github/release-please-config.json`, `.github/.release-please-manifest.json`) keeps a release PR titled `chore: release X.Y.Z` open on `main`; merging it tags `vX.Y.Z` and publishes the GitHub Release. Versions come from Conventional Commits; `docs:` and `chore:` are visible changelog sections, so either one alone opens a patch release (`ci:`, `test:`, `build:`, `style:` stay hidden and release nothing); Renovate commits and PR titles read `deps(renovate): upgrading <package> from <old> to <new>` (groups: `deps(renovate): upgrading <group>`), on `renovate/` branches labelled `type/renovate`, so they land in the changelog's Dependencies section. Never set `release-as` in the config. Never edit `CHANGELOG.md`. See `docs/workflow.md`.

## Gotchas

- **`New(apiKey Secret, opts ...ClientOption)`.** The key is positional; an empty key returns `ErrEmptyAPIToken`. `Secret` renders as `****`; call `.Expose()` only at the HTTP boundary.
- **Concrete services.** `Client` fields are `*XxxService` structs; there are no service interfaces or `New*Service` constructors. Consumers declare their own interfaces.
- **Pointer fields.** Every writable scalar in a request body is a pointer with `omitempty`; callers write `new(true)` (no `Ptr` helper). IDs stay plain `string`. Read-only numerics use `omitzero`.
- **List slices use `omitzero`.** A list slice in an object body (`Profile`/`CreateProfileRequest` `Denylist`/`Allowlist`, `Privacy.Blocklists`/`Natives`, `ParentalControl.Services`/`Categories`) replaces the whole list: nil is not sent, a non-nil empty slice is sent as `[]` and clears the list. `forWrite`/`writeForms` must keep an empty slice non-nil.
- **Rewrites never go in a profile body.** The API rejects them (`400 extraneous` at `/rewrites`): `Profile.Rewrites` is read-only on `Update`, `CreateProfileRequest` has no `Rewrites`; use `Client.Rewrites`.
- **No child update on blocklists, natives or TLDs.** The API has no PATCH there (`notFound`) and those entries have no `active` key, so `PrivacyBlocklistsService`, `PrivacyNativesService` and `SecurityTLDsService` have no `Update` and their `Add…Request`s no `Active`. Don't add them back.
- **`forWrite`.** Read-only fields are cleared by one unexported `forWrite()` per type on a deep copy, never through struct tags and never on the caller's value. Only `Profile`, `CreateProfileRequest`, `Privacy`, `PrivacyBlocklist`, `ParentalControl`, `ParentalControlServiceEntry`, `SetupLinkedIP` and `Rewrite` have one.
- **Generic analytics responses.** Each family has its own row type in `AnalyticsResponse[T]` / `AnalyticsTimeSeriesResponse[T]`; destinations are `DestinationCountries` and `DestinationCompanies`; the API has no `domains;series`.
- **`Logs.Stream` end.** It is an `iter.Seq2`; a clean server close ends iteration with no error (no `io.EOF`), a cancelled ctx yields one error matching `ctx.Err()`.
- **Errors.** Wrapped once as `<operation>: <METHOD> <escaped path>: …`; `*url.Error` is dropped so no URL leaks. Sentinels `ErrNotFound`, `ErrUnauthorized`, `ErrDuplicate`, `ErrInvalidRequest`.
- **`Profile` (detail) vs `ProfileSummary` (list item)** are distinct types.
- **`SecurityTLDsService`** is deprecated but kept; the README must never contain the word "deprecated" (v1 design G1 check).

## Reference

- Go standards: `~/.config/reference/go-standards.md`
- NextDNS public docs: https://nextdns.github.io/api/
- v1 design: `docs/designs/2026-11-28-nextdns-v1-design.md`
