# Migrating from v0.x to v1

Every breaking change from v0.15 to v1, in the order you will hit them. On a release before v0.15, also read section 13.

## 1. Import path

The module is `github.com/jacaudi/nextdns` and the package sits at its root.

```bash
go get github.com/jacaudi/nextdns
```

```go
// v0.x
import "github.com/jacaudi/nextdns-go/nextdns"

// v1
import "github.com/jacaudi/nextdns"
```

The package name stays `nextdns`. Go 1.27 or newer is required.

## 2. `New(apiKey, …)`

The API key is `New`'s first argument. `WithAPIKey` is removed.

```go
// v0.x
client, err := nextdns.New(nextdns.WithAPIKey(nextdns.Secret(key)))

// v1
client, err := nextdns.New(nextdns.Secret(key))
```

An empty key returns `ErrEmptyAPIToken`. `WithBaseURL`, `WithHTTPClient` and `WithLogger` are unchanged.

The `User-Agent` is now `jacaudi-nextdns/<version> (+https://github.com/jacaudi/nextdns)`.

## 3. Removed interfaces and constructors

Each `Client` field is a concrete `*XxxService` struct with the same name as the v0 interface. The constructors are removed: `NewAllowlistService`, `NewAnalyticsService`, `NewDenylistService`, `NewLogsService`, `NewParentalControlService`, `NewParentalControlServicesService`, `NewParentalControlCategoriesService`, `NewPrivacyService`, `NewPrivacyBlocklistsService`, `NewPrivacyNativesService`, `NewProfilesService`, `NewRewritesService`, `NewSecurityService`, `NewSecurityTldsService`, `NewSettingsService`, `NewSettingsBlockPageService`, `NewSettingsLogsService`, `NewSettingsPerformanceService`, `NewSetupService`, `NewSetupLinkedIPService`. Use the fields on the client from `New`.

To fake a service in tests, declare the interface you need in your own package:

```go
type profileGetter interface {
	Get(context.Context, *nextdns.GetProfileRequest) (*nextdns.Profile, error)
}

func load(ctx context.Context, p profileGetter, id string) (*nextdns.Profile, error) {
	return p.Get(ctx, &nextdns.GetProfileRequest{ProfileID: id})
}

// production: load(ctx, client.Profiles, "abc123")
```

## 4. Renames

JSON keys are unchanged. A renamed type keeps its other fields and methods under their old names: `Active`, `Recreation`, `Content`, `Description`, `Entries`, `UpdatedOn`, `Options`, `Pagination`, `Series`, and `SecurityTLDsService`'s `Add`, `Create`, `Delete`, `List` (its `Update` is removed, section 5).

| v0.x | v1 |
|---|---|
| `Allowlist` (entry type) | `AllowlistEntry` |
| `Denylist` (entry type) | `DenylistEntry` |
| `ParentalControlServices` (entry type) | `ParentalControlServiceEntry` |
| `ParentalControlCategories` (entry type) | `ParentalControlCategoryEntry` |
| `PrivacyBlocklists` (entry type) | `PrivacyBlocklist` |
| `PrivacyNatives` (entry type) | `PrivacyNative` |
| `Rewrites` (entry type) | `Rewrite` |
| `SecurityTlds` (entry type) | `SecurityTLD` |
| `SecurityTldsService`, `Client.SecurityTlds` | `SecurityTLDsService`, `Client.SecurityTLDs` |
| `AddSecurityTldsRequest`, `CreateSecurityTldsRequest`, `DeleteSecurityTldsRequest`, `ListSecurityTldsRequest` | `AddSecurityTLDsRequest`, `CreateSecurityTLDsRequest`, `DeleteSecurityTLDsRequest`, `ListSecurityTLDsRequest` |
| `CreateSecurityTldsRequest.SecurityTlds` | `CreateSecurityTLDsRequest.SecurityTLDs` |
| `DeleteSecurityTldsRequest.TldID` | `DeleteSecurityTLDsRequest.TLDID` |
| `Security.AiThreatDetection` | `Security.AIThreatDetection` |
| `Security.Nrd` | `Security.NRD` |
| `Security.HighRiskTlds` | `Security.HighRiskTLDs` |
| `Settings.Csam` | `Settings.CSAM` |
| `SettingsPerformance.Ecs` | `SettingsPerformance.ECS` |
| `SettingsPerformance.CnameFlattening` | `SettingsPerformance.CNAMEFlattening` |
| `Setup.Ipv4`, `Setup.Ipv6`, `Setup.Dnscrypt` | `Setup.IPv4`, `Setup.IPv6`, `Setup.DNSCrypt` |
| `SetupLinkedIP.Ddns` (`string`) | `SetupLinkedIP.DDNS` (`*string`) |
| `AnalyticsService.GetStatus`, `GetStatusSeries` | `Status`, `StatusSeries` |
| `GetDomains` | `Domains` |
| `GetQueryTypes`, `GetQueryTypesSeries` | `QueryTypes`, `QueryTypesSeries` |
| `GetReasons`, `GetReasonsSeries` | `Reasons`, `ReasonsSeries` |
| `GetIPs`, `GetIPsSeries` | `IPs`, `IPsSeries` |
| `GetDNSSEC`, `GetDNSSECSeries` | `DNSSEC`, `DNSSECSeries` |
| `GetEncryption`, `GetEncryptionSeries` | `Encryption`, `EncryptionSeries` |
| `GetIPVersions`, `GetIPVersionsSeries` | `IPVersions`, `IPVersionsSeries` |
| `GetProtocols`, `GetProtocolsSeries` | `Protocols`, `ProtocolsSeries` |
| `GetDevices`, `GetDevicesSeries` | `Devices`, `DevicesSeries` |
| `GetDestinations` with `DestinationCountries` | `DestinationCountries` |
| `GetDestinations` with `DestinationGAFAM` | `DestinationCompanies` |
| `GetDestinationsSeries` | `DestinationCountriesSeries`, `DestinationCompaniesSeries` |
| `GetAnalyticsDestinationsRequest`, `GetAnalyticsDestinationsTimeSeriesRequest` | `GetAnalyticsRequest`, `GetAnalyticsTimeSeriesRequest` |
| `AnalyticsEntry`, `AnalyticsTimeSeriesEntry` | one row type per family (section 8) |
| `AnalyticsDNSSECResponse`, `AnalyticsEncryptionResponse`, `AnalyticsIPVersionResponse`, `AnalyticsProtocolResponse` | `AnalyticsResponse[AnalyticsDNSSECEntry]`, `…[AnalyticsEncryptionEntry]`, `…[AnalyticsIPVersionEntry]`, `…[AnalyticsProtocolEntry]` |
| `AnalyticsDNSSECTimeSeriesResponse`, `AnalyticsEncryptionTimeSeriesResponse`, `AnalyticsIPVersionTimeSeriesResponse`, `AnalyticsProtocolTimeSeriesResponse` | `AnalyticsTimeSeriesResponse[AnalyticsDNSSECTimeSeriesEntry]`, and so on |

## 5. Removals

| Removed | Use instead |
|---|---|
| `Security.Csam` | `Settings.CSAM` |
| `Security.IdnHomographs`, `Security.Typosquatting`, `Security.Dga` | nothing: the API ignored them and always returned `false` |
| `Security.Tlds` | `Client.SecurityTLDs`, or a `Denylist` entry such as ID `"zip"` |
| `GetDomainsSeries`, `GetAnalyticsDomainsTimeSeriesRequest` | `Domains`: the API has no `domains;series` endpoint |
| `WithRateLimitObserver`, `RateLimit` (`Limit`, `Remaining`, `Reset`) | nothing: NextDNS sends no rate-limit headers |
| `ListProfileRequest.Cursor`, `ListProfilesResponse.Cursor` | nothing: `/profiles` is not paginated |
| `DestinationType`, its `String` method, `DestinationCountries` and `DestinationGAFAM` constants | `DestinationCountries` and `DestinationCompanies` methods |
| `UpdateProfileRequest.MarshalJSON` | nothing: read-only fields are stripped before sending (section 7) |
| `PrivacyBlocklistsService.Update`, `PrivacyNativesService.Update`, `SecurityTldsService.Update` and their `UpdatePrivacyBlocklistsRequest`, `UpdatePrivacyNativesRequest`, `UpdateSecurityTldsRequest` | `Delete` to remove an entry, `Add` to restore it: the API has no PATCH for these entries (it answers `notFound`) and they have no active state |
| `AddPrivacyBlocklistsRequest.Active`, `AddPrivacyNativesRequest.Active`, `AddSecurityTldsRequest.Active` | nothing: these entries have no active state; an added entry is on |
| `CreateProfileRequest.Rewrites` | `Client.Rewrites.Create` after `Profiles.Create`: the API rejects rewrites in a profile body |

## 6. Pointer fields and `new(v)`

Every writable scalar in a request body is a pointer with `omitempty` (`*bool`, `*string`, typed-enum pointers); nested structs are pointers, and list slices use `omitzero` (section 7). Write values with Go's `new(expr)`:

```go
err := client.Security.Update(ctx, &nextdns.UpdateSecurityRequest{
	ProfileID: "abc123",
	Security:  &nextdns.Security{AIThreatDetection: new(true)},
})
```

Read with a nil check: `if s.NRD != nil && *s.NRD { … }`. IDs stay plain `string`.

## 7. Create and update semantics

- An omitted (nil) field is not sent. On `Update` the server keeps its value; on `Create` it applies its default. v0 sent unset `bool`s as `false`, which switched protections off.
- A slice inside an object update or create (`Profile.Denylist`/`Allowlist`, `CreateProfileRequest.Denylist`/`Allowlist`, `Privacy.Blocklists`/`Natives`, `ParentalControl.Services`/`Categories`) replaces the whole list. A nil slice is not sent, so the server keeps the list; a non-nil empty slice (`[]*nextdns.DenylistEntry{}`) is sent as `[]` and clears it. Change one entry through the child service (`Client.Denylist`, `Client.Allowlist`, `Client.PrivacyBlocklists`, `Client.PrivacyNatives`, `Client.ParentalControlServices`, `Client.ParentalControlCategories`).
- `Profile.Rewrites` is read-only on `Update` and is never sent: the API rejects rewrites in a profile body (`400 extraneous`, pointer `/rewrites`), on `PATCH /profiles/:id` and on `POST /profiles` alike, which is why `CreateProfileRequest` has no `Rewrites` field. Add and delete rewrites through `Client.Rewrites`.
- `ParentalControl.Recreation` with no day interval and no `Timezone` (the empty schedule `{"times":{},"timezone":null}` a `Get` returns) is not sent on `Profiles.Create`, `Profiles.Update` or `ParentalControl.Update`: in a PATCH it resets every service and category `recreation` flag, while flags re-sent in the `services`/`categories` arrays are kept (live acceptance, 2026-11-29). A schedule with any day interval or a `Timezone` is sent unchanged.
- Read-only fields (for example `Profile.ID`, `Fingerprint`, `Rewrites` and `Setup`, every `PrivacyBlocklist` field but `ID`, `ParentalControlServiceEntry.Website`, `Rewrite.ID` and `Type`, every `SetupLinkedIP` field but `DDNS`) are never sent, so a Get → change → Update round trip works. Your value is never modified.

## 8. Analytics: per-family types and the `Destinations` split

Each family returns `*AnalyticsResponse[T]` or `*AnalyticsTimeSeriesResponse[T]` with its own row type, keyed by the field the API sends: `AnalyticsStatusEntry.Status`, `AnalyticsDomainEntry.Domain` (plus `Root`, `Tracker`), `AnalyticsCountryEntry.Code`, `AnalyticsCompanyEntry.Company`, and so on. The shared `AnalyticsEntry` row type is gone; read the family's own fields.

```go
// v0.x
res, err := client.Analytics.GetDestinations(ctx, &nextdns.GetAnalyticsDestinationsRequest{
	ProfileID: "abc123", Type: nextdns.DestinationCountries,
})
for _, e := range res.Data { fmt.Println(e.ID, e.Queries) }

// v1
res, err := client.Analytics.DestinationCountries(ctx, &nextdns.GetAnalyticsRequest{ProfileID: "abc123"})
for _, e := range res.Data { fmt.Println(e.Code, e.Queries) }
```

## 9. Type changes

| Field | v0.x | v1 |
|---|---|---|
| `AnalyticsOptions.From`/`To`, `LogsQueryOptions.From`/`To` | `string` | `TimeRef`: `TimeNow`, `TimeAgo(24*time.Hour)`, `TimeRFC3339(t)`, `TimeUnix(t)` |
| `AnalyticsTimeSeriesOptions.Interval` | `string` | `TimeSeriesInterval` |
| `AnalyticsTimeSeriesOptions.Alignment` | `string` | `TimeSeriesAlignment` (`AlignmentStart`, `AlignmentEnd`, `AlignmentClock`) |
| `AnalyticsTimeSeriesOptions.Partials` | `string` | `TimeSeriesPartials` (`PartialsNone`, `PartialsStart`, `PartialsEnd`, `PartialsAll`) |
| `GetAnalyticsDomainsRequest.Status` | `LogStatus` | `[]LogStatus` (nil means all) |
| `SettingsLogs.Location` | `string` | `*LogLocation` (`LogLocationUS`, `LogLocationEU`, `LogLocationCH`) |
| `PrivacyBlocklist.Name`, `Website` | `string` | `*string` |

## 10. Errors

- Every error names its operation and request: `get profile: GET /profiles/abc123: …`. The path is escaped.
- Errors no longer contain a `*url.Error` (its text carried the full URL). Replace `errors.As(err, &urlErr)` with `errors.As(err, &netErr)` on a `net.Error`, or `errors.Is(err, context.DeadlineExceeded)`; the inner error is still in the chain.
- Branch with the sentinels: `errors.Is(err, nextdns.ErrNotFound)` (404), `ErrUnauthorized` (403), `ErrDuplicate` (an error detail with code `duplicate`). `IsNotFound`, `IsAuthError`, `IsDuplicateError` and `HasErrorCode` remain.
- `ErrorResponse.Errors` is `[]ErrorDetail` (was an anonymous struct); each `ErrorDetail.Source` has `Parameter` and `Pointer` (a JSON pointer into the request body).
- A nil request or an empty, `.` or `..` ID returns an error wrapping `ErrInvalidRequest`. The part of an ID before its first `;` counts, so `;x` and `..;x` are rejected too. A nil context returns an error instead of panicking.

## 11. `Logs.Stream` end

A clean server close now ends iteration without an error; v0 yielded `(nil, io.EOF)` last. Code that waits for `io.EOF` still compiles but never sees it: remove the check and treat the loop's end as the clean close.

```go
for entry, err := range client.Logs.Stream(ctx, req) {
	if err != nil { // a real failure, or ctx cancelled (errors.Is(err, context.Canceled))
		return err
	}
	process(entry)
}
// clean close
```

## 12. `SecurityTLDsService` is deprecated

`Client.SecurityTLDs` and `SecurityTLDsService` are kept but deprecated: NextDNS deprecated manual TLD blocking. Block a TLD with a `Denylist` entry (for example ID `"zip"`). The endpoints have no scheduled removal date.

## 13. Coming from before v0.15

v0.14.0 also broke these; each row gives the v1 form.

| Before v0.14 | v1 |
|---|---|
| `WithDebug()`, `Client.Debug` | `WithLogger(slog.New(…))`; debug records at `slog.LevelDebug` |
| `Profiles` (list-item type) | `ProfileSummary` |
| `WithAPIKey("key")` (`string`) | `New(nextdns.Secret("key"))`: the key is `New`'s first argument (section 2) |
| `string`/`int` enum fields | typed: `LogStatus`, `SortOrder`, `DNSProtocol`, `LogRetention`; a `string` variable needs a conversion, and a pointer field (for example `SettingsLogs.Retention *LogRetention`) takes `new(nextdns.Retention1d)` (section 6) |
| default client from `cleanhttp` | 30 s overall timeout, TLS 1.3 minimum; pass your own via `WithHTTPClient` |

Details: the 0.14.0 BREAKING CHANGES in [CHANGELOG.md](../CHANGELOG.md) and [GitHub Releases](https://github.com/jacaudi/nextdns-go/releases).
