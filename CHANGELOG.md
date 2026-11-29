# Changelog

## [1.0.1](https://github.com/jacaudi/nextdns/compare/v1.0.0...v1.0.1) (2026-11-29)


### Dependencies

* **renovate:** upgrading GitHub Actions ([6c64ebe](https://github.com/jacaudi/nextdns/commit/6c64ebe02a0584485256ef4ddb94b65ba413c3dc))
* **renovate:** upgrading golang.org/x/vuln from v1.9.0 to v1.10.0 ([f0497b6](https://github.com/jacaudi/nextdns/commit/f0497b655cbc3586bb91fc5b2ec0149088f79047))

## [1.0.0](https://github.com/jacaudi/nextdns/compare/v0.15.1...v1.0.0) (2026-11-29)


### ⚠ BREAKING CHANGES

* PrivacyBlocklistsService.Update, PrivacyNativesService.Update and SecurityTldsService.Update are removed, with their request types UpdatePrivacyBlocklistsRequest, UpdatePrivacyNativesRequest and UpdateSecurityTldsRequest, and the Active fields of AddPrivacyBlocklistsRequest, AddPrivacyNativesRequest and AddSecurityTldsRequest. Use Delete to remove an entry and Add to restore it.
* CreateProfileRequest.Rewrites is removed and Profiles.Update no longer sends Profile.Rewrites; the API rejects rewrites in a profile body. Use Client.Rewrites.Create.
* the writable fields of Settings, SettingsLogs, SettingsLogsDrop, SettingsBlockPage, SettingsPerformance, SetupLinkedIP, DenylistEntry, AllowlistEntry, Rewrite, Profile and CreateProfileRequest are pointers; omitted fields keep the server's value or default. Read-only profile fields (id, fingerprint, setup, linked-IP servers/ip/updateToken, rewrite id/type, blocklist and service metadata) are never sent. UpdateProfileRequest.MarshalJSON is removed.
* Denylist is renamed DenylistEntry, Allowlist AllowlistEntry and Rewrites Rewrite; Setup.Ipv4, Ipv6 and Dnscrypt are renamed IPv4, IPv6 and DNSCrypt; SetupLinkedIP.Ddns is renamed DDNS; SettingsPerformance.Ecs and CnameFlattening are renamed ECS and CNAMEFlattening; Settings.Csam is renamed CSAM.
* SettingsLogs.Location is a LogLocation (LogLocationUS, LogLocationEU, LogLocationCH) instead of a string.
* /profiles is not paginated; ListProfileRequest.Cursor and ListProfilesResponse.Cursor are removed.
* fields are pointers; omitted fields keep the server's value instead of being sent as `false`; read-only blocklist and service fields are never sent. `Security`, `Privacy`, `ParentalControl`, `ParentalControlRecreation`, `ParentalControlRecreationInterval`, `ParentalControlServiceEntry` and `ParentalControlCategoryEntry` scalars become `*bool`/`*string`; `PrivacyBlocklist.Name`/`Website` become `*string` (the API sends null); `ParentalControlServiceEntry` gains the read-only `Website`. `SecurityTLDsService` and `Client.SecurityTLDs` carry the updated deprecation note.
* GC8 renames, JSON keys unchanged:
    - `Security.AiThreatDetection` → `AIThreatDetection`, `Security.Nrd` → `NRD`, `Security.HighRiskTlds` → `HighRiskTLDs`
    - `SecurityTlds` → `SecurityTLD`; `CreateSecurityTldsRequest`, `ListSecurityTldsRequest`, `AddSecurityTldsRequest`, `UpdateSecurityTldsRequest`, `DeleteSecurityTldsRequest` → `…SecurityTLDsRequest`; field `CreateSecurityTLDsRequest.SecurityTlds` → `SecurityTLDs`; field `TldID` → `TLDID`
    - `PrivacyBlocklists` → `PrivacyBlocklist`, `PrivacyNatives` → `PrivacyNative`
    - `ParentalControlServices` → `ParentalControlServiceEntry`, `ParentalControlCategories` → `ParentalControlCategoryEntry`
* `IdnHomographs`, `Typosquatting` and `Dga` are ignored by the API; `Csam` is replaced by `Settings.Csam` (renamed `CSAM` in a later commit); `Tlds` is removed (block TLDs with the Denylist).
* a clean server close no longer yields (nil, io.EOF); the iteration simply ends. Code that waited for io.EOF still compiles, so check it: an errors.Is(err, io.EOF) branch never runs now. A cancelled context yields exactly one error matching ctx.Err().
* the AnalyticsService methods lose their Get prefix: GetStatus → Status, GetStatusSeries → StatusSeries, GetDomains → Domains, GetDevices → Devices, GetDevicesSeries → DevicesSeries, GetQueryTypes → QueryTypes, GetQueryTypesSeries → QueryTypesSeries, GetReasons → Reasons, GetReasonsSeries → ReasonsSeries, GetIPs → IPs, GetIPsSeries → IPsSeries, GetDNSSEC → DNSSEC, GetDNSSECSeries → DNSSECSeries, GetEncryption → Encryption, GetEncryptionSeries → EncryptionSeries, GetIPVersions → IPVersions, GetIPVersionsSeries → IPVersionsSeries, GetProtocols → Protocols, GetProtocolsSeries → ProtocolsSeries.
* AnalyticsEntry, AnalyticsTimeSeriesEntry, the per-family Analytics…Response and Analytics…TimeSeriesResponse types and DestinationType (with its constants) are removed. Responses are AnalyticsResponse[T] / AnalyticsTimeSeriesResponse[T] of per-family entries (AnalyticsStatusEntry, AnalyticsDomainEntry, …) carrying the keys the API sends. GetDestinations and GetDestinationsSeries, with GetAnalyticsDestinationsRequest and GetAnalyticsDestinationsTimeSeriesRequest, are replaced by DestinationCountries(Series) and DestinationCompanies(Series), which take GetAnalyticsRequest / GetAnalyticsTimeSeriesRequest.
* Analytics.GetDomainsSeries and GetAnalyticsDomainsTimeSeriesRequest are removed; the API answers 404 for domains;series. Use the domains endpoint without a series.
* AnalyticsOptions.From/To and LogsQueryOptions.From/To are TimeRef (build with TimeNow, TimeAgo, TimeRFC3339 or TimeUnix); AnalyticsTimeSeriesOptions.Interval, Alignment and Partials are the typed TimeSeriesInterval, TimeSeriesAlignment and TimeSeriesPartials; the GetAnalyticsDomainsRequest Status filter is []LogStatus, sent as one comma-joined status value.
* error text reads "<operation>: <METHOD> <path>: …", e.g. "list allowlist: GET /profiles/abc/allowlist: …"; the "error making a request to …" wording is gone.
* Client.SecurityTlds is Client.SecurityTLDs and its type is SecurityTLDsService.
* the XxxService interfaces and NewXxxService constructors are removed; Client fields are *XxxService. Declare your own narrow interface for fakes.
* error text now carries "<METHOD> <path>: " and never the request URL; match errors with errors.Is or errors.As, not by text.
* ErrorResponse.Errors is []ErrorDetail; use errors.Is with ErrNotFound, ErrUnauthorized or ErrDuplicate.
* RateLimit and WithRateLimitObserver are removed; NextDNS sends no X-RateLimit headers.
* WithAPIKey is removed; call New(apiKey, opts...). New returns ErrEmptyAPIToken for an empty key.
* the import path is now github.com/jacaudi/nextdns (package nextdns at the module root); Go 1.27 or newer is required.

### Features

* add error sentinels and name the error detail type ([d115fed](https://github.com/jacaudi/nextdns/commit/d115fed8e79c958b2507402376883cfcb6383f42))
* drop the Get prefix from analytics methods ([6dc1489](https://github.com/jacaudi/nextdns/commit/6dc1489aca09385acbfdcb1aaa96e40786a73fe0))
* end Logs.Stream by returning instead of yielding io.EOF ([2c22e42](https://github.com/jacaudi/nextdns/commit/2c22e427a73654b343dfcce10d08a26f34f537b6))
* give each analytics family its own row type and split Destinations ([9e6b28a](https://github.com/jacaudi/nextdns/commit/9e6b28a791f3cd70466ce5c0fedfa4b28c4e240c))
* move the module to github.com/jacaudi/nextdns with the package at the root ([bb2898f](https://github.com/jacaudi/nextdns/commit/bb2898f348ab9483e2ddf04f75060909e24a86fc))
* name service errors after their operation ([15e28ed](https://github.com/jacaudi/nextdns/commit/15e28edba9392ba27a427e4b6d59356c78ed1805))
* name the method and path in request errors ([077ae68](https://github.com/jacaudi/nextdns/commit/077ae680a1fc67a3c4e9feda04eb39f4e340b382))
* remove GetDomainsSeries ([8018afe](https://github.com/jacaudi/nextdns/commit/8018afe9c5348f0fcf5808ec8235b5d645f5bf54))
* remove the child updates the API does not support ([d094a54](https://github.com/jacaudi/nextdns/commit/d094a540331d879db838726ed7d1d6d501ceee61))
* remove the deprecated security fields ([c595aeb](https://github.com/jacaudi/nextdns/commit/c595aeb455e889c627bbe4306ce4ebc7299f56bd))
* remove the profile list cursor ([e27a3c7](https://github.com/jacaudi/nextdns/commit/e27a3c7b1b8808681065d44ef3671ae27aa9ed3d))
* remove WithRateLimitObserver ([a945624](https://github.com/jacaudi/nextdns/commit/a945624eed64e4b5220fb89c34c2e7a93b8b9cb4))
* rename SecurityTlds to SecurityTLDs ([797f7ea](https://github.com/jacaudi/nextdns/commit/797f7eae558e56a8140dcb09e958a28d7a02d521))
* rename the list, rewrite, setup and settings types ([016db33](https://github.com/jacaudi/nextdns/commit/016db33eb719503c91d321b6621c3670cbb2d2ef))
* rename the security, privacy and parental-control types ([91f1267](https://github.com/jacaudi/nextdns/commit/91f12679f083b6adda4fac12bd0e50cd5592715e))
* replace the service interfaces with concrete service types ([5b57f03](https://github.com/jacaudi/nextdns/commit/5b57f038d28ddef4e7307bf2becf1a96798a2d0f))
* send jacaudi-nextdns/&lt;version&gt; as the User-Agent ([0c9781c](https://github.com/jacaudi/nextdns/commit/0c9781c375d20e47fa3276f3c1b86cdf5e515694))
* send only the security, privacy and parental-control fields the caller sets ([c6d8499](https://github.com/jacaudi/nextdns/commit/c6d84992e424688b15100c083a11ec5440c3f9dc))
* send only the settings, setup, list and profile fields the caller sets ([c2f3d68](https://github.com/jacaudi/nextdns/commit/c2f3d68ab79c1327c7270a9094e4422df4bb839f))
* take the API key as New's first argument ([3423bc5](https://github.com/jacaudi/nextdns/commit/3423bc555fa403eab2ed74b8e6204875496002b5))
* type SettingsLogs.Location as LogLocation ([436f7e2](https://github.com/jacaudi/nextdns/commit/436f7e242ce1a094d76c7e7ab04532b47a44979b))
* type the analytics and logs time options ([4fbae29](https://github.com/jacaudi/nextdns/commit/4fbae29d0432cfb43496bc91027dd91533115301))


### Bug Fixes

* cap each SSE event's joined data at 1 MiB ([04cb59a](https://github.com/jacaudi/nextdns/commit/04cb59a8132115bc95ba4db5ea9872417359f175))
* **examples:** quote log domains so control bytes are escaped ([66b19ca](https://github.com/jacaudi/nextdns/commit/66b19ca8fae627ac76cb5ec98dde841297f6b5a8))
* keep log download tokens out of errors and debug logs ([93e510f](https://github.com/jacaudi/nextdns/commit/93e510fd4ca577bfd6743a18c3d20294bea7c774))
* redact secrets in slog and the auth transport, and dial with a 5 s timeout ([bdc3b95](https://github.com/jacaudi/nextdns/commit/bdc3b95fc668157ff403cdf1770069aa2da98b0e))
* redact the linked-IP update token in debug logs and errors ([10a4b3b](https://github.com/jacaudi/nextdns/commit/10a4b3bee6b6e58d6af6718406d704473d08bf0f))
* reject a path ID that is empty before its first semicolon ([0ef2f42](https://github.com/jacaudi/nextdns/commit/0ef2f42512c3f2061b174be9627db2d00539dbab))
* report dev for a devel dependency in the User-Agent ([399f30c](https://github.com/jacaudi/nextdns/commit/399f30c2155293ed205ec1e5558210e517d910ec))
* return a malformed error when a profile create response has no id ([e430fa9](https://github.com/jacaudi/nextdns/commit/e430fa9321e292d554b14eaf0058bd792851f30e))
* return a malformed error when a rewrite create response has no data ([6ba996f](https://github.com/jacaudi/nextdns/commit/6ba996fcf052fa7e71dec577bac52ad676a53282))
* send an empty list as [] so an object update can clear it ([34ec89d](https://github.com/jacaudi/nextdns/commit/34ec89d6b9bfbbdcc311a9ac296eb987d1429ab4))
* send the API key only over the base URL's scheme ([90f01f2](https://github.com/jacaudi/nextdns/commit/90f01f2c4c95b35209db393807fc1ab900173f4c))
* stop sending an empty recreation schedule in profile writes ([154f1b6](https://github.com/jacaudi/nextdns/commit/154f1b6961cc00a19c219f22f16ae9b649a68fe9))
* stop sending rewrites in profile writes ([cc99a61](https://github.com/jacaudi/nextdns/commit/cc99a611cc36553a855a9a42b7f6e66164a85e1b))


### Refactors

* drop the redundant request context copy in send ([e09e2f2](https://github.com/jacaudi/nextdns/commit/e09e2f24ee3cea3645d9f3bf8d46b3922d04b6b2))
* fix the go-tricorder findings ([49bf51f](https://github.com/jacaudi/nextdns/commit/49bf51f2b65f278d1facc5dce96fe4910a667831))
* send every service request through one helper ([369b4ca](https://github.com/jacaudi/nextdns/commit/369b4caf064e69abd599e9f4bfc1f15e5b07fef2))


### Documentation

* add the current copyright holder to the license ([4e0b370](https://github.com/jacaudi/nextdns/commit/4e0b3708761e96e4476c49523246237f539d431b))
* **design:** nextdns v1.0.0 design ([dbf66a0](https://github.com/jacaudi/nextdns/commit/dbf66a0d3b15b44869e53e9720c94a05eb94ba0b))
* **design:** record the v1 decisions as built ([31d1bec](https://github.com/jacaudi/nextdns/commit/31d1bec4ddbd07d796c528c462bd619000d4fbe5))
* drop history and private references from godoc ([3f271ab](https://github.com/jacaudi/nextdns/commit/3f271ab56b2a7095031a1c316a288be37840f5f8))
* **examples:** build the examples inside the main module and run them through run() ([17a7384](https://github.com/jacaudi/nextdns/commit/17a73845ed4e1a7cdf8c823fd3e6716da7e5ae20))
* **examples:** run each example through run() error ([3fc0ab3](https://github.com/jacaudi/nextdns/commit/3fc0ab32a11da0b93a3e83d4806446b068390776))
* point repository links at github.com/jacaudi/nextdns ([eabec2a](https://github.com/jacaudi/nextdns/commit/eabec2a7d949536386e89e4f91b9f7e64024b614))
* record the live-confirmed recreation reset and acceptance results ([5424a5b](https://github.com/jacaudi/nextdns/commit/5424a5bb13e6bbd4036aeefe6071ffa77db1fa75))
* rewrite the v0.x to v1 migration guide ([7a1f7c6](https://github.com/jacaudi/nextdns/commit/7a1f7c6bd6d971539ade24a90518b85fdc01250a))
* say an ID empty before its first semicolon is rejected ([4ea9644](https://github.com/jacaudi/nextdns/commit/4ea96448969ad23ea7118b294035e341c5c85afb))
* say empty slices are not sent and fix the migrating enum row ([5ef11dc](https://github.com/jacaudi/nextdns/commit/5ef11dce0993d923e8cf00c47ec962d704a9b74b))
* update the README, contributing guide and workflow for v1 ([052b895](https://github.com/jacaudi/nextdns/commit/052b89567aa1b3f4f10a1f19b89705fd900c652e))


### Miscellaneous Chores

* update the agent notes for v1 ([2089430](https://github.com/jacaudi/nextdns/commit/2089430b9a3a977e20ebb3dc07a67462b02ae599))

## [0.15.1](https://github.com/jacaudi/nextdns-go/compare/v0.15.0...v0.15.1) (2026-11-29)


### Bug Fixes

* **deprecate:** point the module at github.com/jacaudi/nextdns ([e0c4018](https://github.com/jacaudi/nextdns-go/commit/e0c401810f0bb0fad5aa8c5b09efe1baf33d17be))

## [0.15.0](https://github.com/jacaudi/nextdns-go/compare/v0.14.1...v0.15.0) (2026-11-28)


### Features

* **analytics:** add the reason filter to GetDomains ([5ed103e](https://github.com/jacaudi/nextdns-go/commit/5ed103ea5f28ee68f6d4f2141d786737ebd2706c))
* **logs:** add stream filters and the raw-mode type and dnssec fields ([65be884](https://github.com/jacaudi/nextdns-go/commit/65be8845ecbbfa68677aecbf7ec8b3cefa5d98c1))
* **privacy:** add rotatingAdDomains and blocklist description ([31647ce](https://github.com/jacaudi/nextdns-go/commit/31647ce47c2d89599ea931a837102b6d015ae83f))
* **profiles:** add the role of each listed profile ([6a68507](https://github.com/jacaudi/nextdns-go/commit/6a68507a5777ea39a9b516cbde3714a534022adc))
* **security:** add highRiskTlds and the other live protections ([40f054e](https://github.com/jacaudi/nextdns-go/commit/40f054e5f15cf468674000064378cfb0ce3f4e68))
* **settings:** add settings.csam and deprecate Security.Csam ([0c2fa76](https://github.com/jacaudi/nextdns-go/commit/0c2fa7679668f85e7d883a933c57cd98fffe3526))


### Bug Fixes

* **analytics:** deprecate GetDomainsSeries ([ae9fd29](https://github.com/jacaudi/nextdns-go/commit/ae9fd29639f1232d6accaac9d979b6b347e79141))
* **analytics:** document the 1-500 limit range ([62cebe3](https://github.com/jacaudi/nextdns-go/commit/62cebe3d2475f1b160a807a08cb43570a32a8ef6))
* **analytics:** fill entry ID from each family's real row key ([3b25aef](https://github.com/jacaudi/nextdns-go/commit/3b25aef094b46d62f50dc9d22d81dc2bff131f99))
* **analytics:** keep row decoding off the exported entry types ([c2fd1fe](https://github.com/jacaudi/nextdns-go/commit/c2fd1fec1977e3eb136f0e3b9dd5f06380600ef0))
* **client:** classify any undecodable error body by status ([e0c23de](https://github.com/jacaudi/nextdns-go/commit/e0c23dec6a4f04f6244b2423534debb71c0b55d4))
* **client:** classify errors by status and require a top-level errors key ([62d9dde](https://github.com/jacaudi/nextdns-go/commit/62d9ddec6e69874e94dd595c2685f173b746e00b))
* **client:** stop WithAPIKey mutating the caller's http.Client ([0cf5289](https://github.com/jacaudi/nextdns-go/commit/0cf5289fcf4f277d134552c21ea36b73dfa2429b))
* correct the CSAM, pagination and rate-limit doc notes ([f0f7cd6](https://github.com/jacaudi/nextdns-go/commit/f0f7cd64e62dbf89eda80cd1000abe3ee4e01a76))
* **logs:** document the http2.ConfigureTransport stream limit ([57f9863](https://github.com/jacaudi/nextdns-go/commit/57f9863f8ecba8bdaddc7a01e6ebd04463a353ea))
* **logs:** exempt Stream from the response header timeout ([121bc30](https://github.com/jacaudi/nextdns-go/commit/121bc30c9e49024ca2b64b9b4871fdda0af27440))
* **logs:** read the DownloadURL from the data wrapper ([844e317](https://github.com/jacaudi/nextdns-go/commit/844e31746bd25c335acb432de0ed17cda3afb51b))
* mark dead and docs-deprecated API surface as deprecated ([16e8f0f](https://github.com/jacaudi/nextdns-go/commit/16e8f0f8d74f05e343b26b0540d8bd5272f67398))
* **nextdns:** escape profile and item IDs in request paths ([12f3bfd](https://github.com/jacaudi/nextdns-go/commit/12f3bfd2621d4c3ccb79717f0cf975a1509679c8))
* **nextdns:** return ErrInvalidRequest for a nil request ([112f9ab](https://github.com/jacaudi/nextdns-go/commit/112f9abcf68ed3aff4f485d917c68346aa0e0e09))


### Documentation

* add CONTRIBUTING guide ([451340d](https://github.com/jacaudi/nextdns-go/commit/451340df38eb78fadf1a3db24db5e6c2eb1c5d57))
* **changelog:** add CHANGELOG.md rebuilt from history with release-please ([72608fa](https://github.com/jacaudi/nextdns-go/commit/72608faf371fdbef32e32b322a6c24df023a0828))
* **contributing:** describe release-please, task ci and current version bumps ([74fac9f](https://github.com/jacaudi/nextdns-go/commit/74fac9f0ab58cb0099cd1193d0eaa06a26828fda))
* describe the task ci and release-please release flow ([26d0dcb](https://github.com/jacaudi/nextdns-go/commit/26d0dcbdf14b23fd7368dfa326fcd3e0789fdbbb))


### Miscellaneous Chores

* **deps:** Update GitHub Actions ([b2404b5](https://github.com/jacaudi/nextdns-go/commit/b2404b5650a27a3aa9cbe9fd495c72e9c70bb031))
* **deps:** Update GitHub Actions to v7 ([41dac26](https://github.com/jacaudi/nextdns-go/commit/41dac2667531721359a7b70544c4481f5f7eff26))

## [0.14.1](https://github.com/jacaudi/nextdns-go/compare/v0.14.0...v0.14.1) (2026-05-29)


### Bug Fixes

* **ci:** add .releaserc.json with explicit plugin list for Go-only repo ([94b34ff](https://github.com/jacaudi/nextdns-go/commit/94b34ff2c12b1ec7aca5b105c9b4f9ac4feb5fe9))
* **ci:** install conventional-changelog-conventionalcommits for preset ([2d3b656](https://github.com/jacaudi/nextdns-go/commit/2d3b65638d64b32ece077d9e124580d44c804da8))


### Documentation

* relocate WORKFLOW.md and MIGRATING.md into docs/; add TOC to README ([bf5cfc7](https://github.com/jacaudi/nextdns-go/commit/bf5cfc7b0715dc94e4d86d78d64b3ac4bcaaaba7))


### Miscellaneous Chores

* drop Makefile (superseded by taskfile.yml) ([98b135b](https://github.com/jacaudi/nextdns-go/commit/98b135bd0d4d73ecbd3706af726f110c9008f08b))
* **gitignore:** add /docs/review/**/* to match plans/prompts pattern ([43c191b](https://github.com/jacaudi/nextdns-go/commit/43c191b230c45aa6df6c99413b3efb780d82efc9))
* remove unused .github/actions/setup composite action ([346fb4f](https://github.com/jacaudi/nextdns-go/commit/346fb4fc2e4e861a1d52d46d06d26a2b79f636bc))
* replace Makefile with taskfile.yml ([5c5c747](https://github.com/jacaudi/nextdns-go/commit/5c5c74761e780049684508e642569df2c7501efc))

## [0.14.0](https://github.com/jacaudi/nextdns-go/compare/v0.13.0...v0.14.0) (2026-05-28)


### ⚠ BREAKING CHANGES

* field types on the listed struct fields changed from string/int to the corresponding named types. Untyped literal usage is unaffected; variable-typed assignment requires explicit conversion. Per F1 review of v1.0.0.
* Client.Debug field and WithDebug() option removed.
* type 'Profiles' renamed to 'ProfileSummary'. Code referencing the type or '[]*Profiles' must update.
* type of NewXxxService return values changed from *xxxService (unexported) to XxxService (interface). In practice no caller can have been using the unexported type, but type assertions on the result will need updating.
* WithAPIKey signature changed from func(string) to func(Secret). Update call sites:
* callers passing cleanhttp.DefaultClient() via WithHTTPClient should switch to passing nil (to use the SDK default) or build their own *http.Client.

### Features

* add Analytics.GetDNSSEC and GetDNSSECSeries ([5aaff00](https://github.com/jacaudi/nextdns-go/commit/5aaff00be274a75d035d291e2062c513e1c8df5d))
* add Analytics.GetEncryption and GetEncryptionSeries ([4507d88](https://github.com/jacaudi/nextdns-go/commit/4507d88d879d5516d2f4d24582944ceb80a32300))
* add Analytics.GetIPs and GetIPsSeries ([2e96973](https://github.com/jacaudi/nextdns-go/commit/2e96973b23a912cac57a3967e36cf5e42ed1268b))
* add Analytics.GetIPVersions and GetIPVersionsSeries ([6256409](https://github.com/jacaudi/nextdns-go/commit/625640914adce673a47a6806164def46549afd89))
* add Analytics.GetProtocols and GetProtocolsSeries ([564ed2c](https://github.com/jacaudi/nextdns-go/commit/564ed2c7e831b594f239656138d2e0ae2e99d80c))
* add Analytics.GetQueryTypes and GetQueryTypesSeries ([9a88a17](https://github.com/jacaudi/nextdns-go/commit/9a88a1741e02f54d845d3408a7cd1c288c3cb907))
* add Analytics.GetReasons and GetReasonsSeries ([20baaca](https://github.com/jacaudi/nextdns-go/commit/20baaca07a19dc175292bcf53b86acffac12a7c3))
* add Delete on ParentalControlServices and Categories ([543c6b0](https://github.com/jacaudi/nextdns-go/commit/543c6b0ce89adde28f84c6f248331ed1173b6d7b))
* add Logs.Download and Logs.DownloadURL ([c5c5584](https://github.com/jacaudi/nextdns-go/commit/c5c5584631d6d5fba6c1721ed3be8ee650390406))
* add Logs.Stream for SSE log streaming ([935f866](https://github.com/jacaudi/nextdns-go/commit/935f866df43cc82933986067927b1e1b47b8b31a))
* add StatusError to LogStatus enum ([2f64fc8](https://github.com/jacaudi/nextdns-go/commit/2f64fc827ed54a8a425255fc8d44a3d914f04c1b))
* enforce strong-typed enums on request and response fields ([195af87](https://github.com/jacaudi/nextdns-go/commit/195af875052c65fa123cc0b3b6807075278c29d9))
* expose rate-limit headers via WithRateLimitObserver ([42b4ef7](https://github.com/jacaudi/nextdns-go/commit/42b4ef787770b61940f01a4ed008cc4b4da483ae))
* introduce Secret type for API key ([1408679](https://github.com/jacaudi/nextdns-go/commit/14086794251af613ac74a595b1f280d5ccb46bad))
* introduce strong-typed enums for API-stable string and int values ([ad511d9](https://github.com/jacaudi/nextdns-go/commit/ad511d968b597785418123c7860cf59f07d48278))
* **logs:** expose SSE event ID on LogEntry; Stream signals clean EOF ([71a516b](https://github.com/jacaudi/nextdns-go/commit/71a516b18747539a0c6536bb666fc6d7414cbbdb))
* NewXxxService constructors return exported interfaces ([bd7eca9](https://github.com/jacaudi/nextdns-go/commit/bd7eca94a405637ef86720d54808cf624473dc63))
* rename Profiles list-item struct to ProfileSummary ([f722c67](https://github.com/jacaudi/nextdns-go/commit/f722c6731daee64d7d13313bc6ec0831b96d47ff))
* replace cleanhttp with stdlib transport + explicit timeouts ([fde18b8](https://github.com/jacaudi/nextdns-go/commit/fde18b8299205947f8dfc0ab84f2fac843635c87))
* replace Debug bool with WithLogger option ([fe27cde](https://github.com/jacaudi/nextdns-go/commit/fe27cde36eb4ecda4f37a4b8a9a48b34a9c4f8b6))
* Secret implements fmt.Formatter to redact across all verbs ([5bfdc3a](https://github.com/jacaudi/nextdns-go/commit/5bfdc3aae3e7d1b6ec2c47dbf199532b50fc38fe))


### Bug Fixes

* add ID field to Profile struct ([300d54d](https://github.com/jacaudi/nextdns-go/commit/300d54d94671d38c0cb519ff2c4517dc1dc83e3a))
* emit raw=1 (not raw=true) on logs query ([cec646d](https://github.com/jacaudi/nextdns-go/commit/cec646d04f95f4142b4ca9da9af2312fc8d68fa0))
* harden authTransport (clone request, Set header, guard nil Transport) ([480b17e](https://github.com/jacaudi/nextdns-go/commit/480b17e5a3ae62602c299281fe1a5163d974f180))
* **http:** restore proxy support and 30s dial timeout in defaultHTTPClient ([7939205](https://github.com/jacaudi/nextdns-go/commit/793920585eccee70cf4856bc30736e76ab4947d7))
* **http:** set Content-Type on body-less non-GET requests ([c6bcc0d](https://github.com/jacaudi/nextdns-go/commit/c6bcc0d05c2d3d13a569f4faf314096acc7009c2))
* **logs:** route Download through handleResponse semantics; clone client for unbounded body ([f5779e0](https://github.com/jacaudi/nextdns-go/commit/f5779e031a2df3a94de10cd74818b6105aea31b0))
* **logs:** SSE parser accepts data: variants; Stream errors routed through parseErrorResponse ([987e67a](https://github.com/jacaudi/nextdns-go/commit/987e67adc9acc26e669a68469be597d3bbdae614))
* **profiles:** exclude Profile.ID from PATCH body via UpdateProfileRequest.MarshalJSON ([5f7496a](https://github.com/jacaudi/nextdns-go/commit/5f7496a781798788230d446f6a0f8115883d73fe))
* **security:** strip X-Api-Key on cross-host redirects ([ca26b37](https://github.com/jacaudi/nextdns-go/commit/ca26b3710acbcacbea5d5b32129eace6b6e227c3))


### Refactors

* **client:** fail-secure trusted-host check; tighten Task 2 docs and tests ([7ce575d](https://github.com/jacaudi/nextdns-go/commit/7ce575d8808fe3f59df8409045a4acb10fe90b27))
* drop discarded unmarshal in seven Update methods ([9191251](https://github.com/jacaudi/nextdns-go/commit/9191251c06c9269411dd199522fd4f8b1b139254))
* drop discarded unmarshal in three more Update methods ([f5a89f6](https://github.com/jacaudi/nextdns-go/commit/f5a89f64ed18423386fa87ac86113b827d5febdf))
* extract Client.parseErrorResponse for shared error decoding ([9e58559](https://github.com/jacaudi/nextdns-go/commit/9e585596af7f25616c43800b2aec33e1bc9ff99e))
* **secret:** document fmt %T/%p carve-out; extract const redacted ([c8076da](https://github.com/jacaudi/nextdns-go/commit/c8076dac61c98ff5538cbcc44abd78c6d3aa254a))
* unify 'add single entry' request shape across services ([b2341b3](https://github.com/jacaudi/nextdns-go/commit/b2341b33944b9a97aec231efff0bff5068da7814))
* unify newRequest and newRequestWithQuery ([e67fa23](https://github.com/jacaudi/nextdns-go/commit/e67fa23243d4c03fa77eceec831db8e878ab35a1))


### Documentation

* add nextdns/doc.go with package-level overview ([aea3276](https://github.com/jacaudi/nextdns-go/commit/aea32763e8d8547196fab8092431a4e3715c2d3c))
* agent guidance at .claude/CLAUDE.md ([6d2cb77](https://github.com/jacaudi/nextdns-go/commit/6d2cb77df34b01ea7a1d71bfbbc9355aa518a949))
* align doc.go HTTP defaults with restored 30s dial and proxy support ([e6d5992](https://github.com/jacaudi/nextdns-go/commit/e6d5992418d313d1c5f567f5c5a0bab6decb9411))
* correct Analytics row count in README (9 → 11) ([8b22ca9](https://github.com/jacaudi/nextdns-go/commit/8b22ca91684c9928accddbc696796dbaae1a41c6))
* **examples:** add analytics example ([ab6746b](https://github.com/jacaudi/nextdns-go/commit/ab6746b63c874eb574bddf00bc0a8a79a54f5159))
* **examples:** add denylist example ([9c0af42](https://github.com/jacaudi/nextdns-go/commit/9c0af42c27ba255e6dedcae6354271cf047b10ba))
* **examples:** add logs example ([9e75346](https://github.com/jacaudi/nextdns-go/commit/9e753468f54bbf7b3f6def1d7ac11881cabaf4bc))
* **examples:** add profiles example ([b07957d](https://github.com/jacaudi/nextdns-go/commit/b07957d7e9811d92d51141e70a9fdf5320f500a0))
* **examples:** demonstrate Get-mutate-Update and typed-error branching ([00142c4](https://github.com/jacaudi/nextdns-go/commit/00142c4195472f8fdedaa7a45f710da10ae0ccd9))
* **examples:** show WithRateLimitObserver and WithLogger in logs example ([1fe99cf](https://github.com/jacaudi/nextdns-go/commit/1fe99cf8300f628cef1df45374368f16398d9582))
* rewrite README for v1.0.0 ([c0b6728](https://github.com/jacaudi/nextdns-go/commit/c0b67287380b42bc9f990442d2357c461ffb4bda))
* v0.x to v1.0.0 migration guide ([8d39bfe](https://github.com/jacaudi/nextdns-go/commit/8d39bfe2412a790ff20bbc8603732cd7e845f707))
* WORKFLOW.md updated for v1.0.0 API; Stream size limit documented ([dd28e02](https://github.com/jacaudi/nextdns-go/commit/dd28e0259d20cf9ab54aa8e0f4f51ab72b180c00))


### Miscellaneous Chores

* ignore docs/prompts/ (session handoff artifacts) ([608b443](https://github.com/jacaudi/nextdns-go/commit/608b443533f0bede68b8136d3f4a95a80409facd))
* replace WriteString(fmt.Sprintf(...)) with fmt.Fprintf in Error() ([f908c00](https://github.com/jacaudi/nextdns-go/commit/f908c00f1c88f58dd8129d7c8c5b3e38b41301bc))
* trivial cleanups (Delete return value, Limit comment) ([ce42039](https://github.com/jacaudi/nextdns-go/commit/ce42039f64e14dd480fa32317d8e8b3441f77c74))

## [0.13.0](https://github.com/jacaudi/nextdns-go/compare/v0.12.0...v0.13.0) (2026-03-28)


### Features

* expose BAV field on Settings struct ([#38](https://github.com/jacaudi/nextdns-go/issues/38)) ([f062954](https://github.com/jacaudi/nextdns-go/commit/f0629542a8b1185523860409fd6626f3895c7435)), closes [#37](https://github.com/jacaudi/nextdns-go/issues/37)

## [0.12.0](https://github.com/jacaudi/nextdns-go/compare/v0.11.0...v0.12.0) (2026-03-28)


### Features

* expose Fingerprint field on Profile struct ([#36](https://github.com/jacaudi/nextdns-go/issues/36)) ([50fbd59](https://github.com/jacaudi/nextdns-go/commit/50fbd59c72d37ca34e3a66e1b5914e29e0991b9f)), closes [#35](https://github.com/jacaudi/nextdns-go/issues/35)


### Miscellaneous Chores

* **deps:** migrate to shared renovate config ([#28](https://github.com/jacaudi/nextdns-go/issues/28)) ([0ec2dd4](https://github.com/jacaudi/nextdns-go/commit/0ec2dd43a17a9bdb633c67baccb7e83024fa5ccf))
* **deps:** update dependency go to 1.25 ([2e31ab1](https://github.com/jacaudi/nextdns-go/commit/2e31ab14c85e7422f0d39009e0ac744b5e90edd8))
* **deps:** update github actions ([c555227](https://github.com/jacaudi/nextdns-go/commit/c5552279ff544aa0df697984d03ae355f6f2eda6))
* **deps:** update jacaudi/github-actions action to v0.8.0 ([5a19afe](https://github.com/jacaudi/nextdns-go/commit/5a19afe840b338e8b93dc6f7db31d675a033c530))

## [0.11.0](https://github.com/jacaudi/nextdns-go/compare/v0.10.0...v0.11.0) (2026-02-01)


### Features

* **profiles:** add pagination support to List method ([969885a](https://github.com/jacaudi/nextdns-go/commit/969885aff1c9e8b099c76881471b62259fc7e89e))

## [0.10.0](https://github.com/jacaudi/nextdns-go/compare/v0.9.0...v0.10.0) (2026-02-01)


### Features

* **privacy-natives:** add Add method for single native ([4333c51](https://github.com/jacaudi/nextdns-go/commit/4333c51571dddff33dd9e0fc55e4ea346bee194e))
* **privacy-natives:** add Delete method for single native ([bcba50f](https://github.com/jacaudi/nextdns-go/commit/bcba50fd08c672fcf140f7befea30304f1acc21a))
* **privacy-natives:** add Update method for single native ([5381bce](https://github.com/jacaudi/nextdns-go/commit/5381bce4905d772cf26c907142fc52cff3003964))

## [0.9.0](https://github.com/jacaudi/nextdns-go/compare/v0.8.0...v0.9.0) (2026-02-01)


### Features

* **security-tlds:** add Add method for single TLD ([dfbc290](https://github.com/jacaudi/nextdns-go/commit/dfbc290b4526895db04fb2403d558585970c8853))
* **security-tlds:** add Delete method for single TLD ([c17a2e3](https://github.com/jacaudi/nextdns-go/commit/c17a2e3318dcb40c4fd0a46321162f89d01a4b5d))
* **security-tlds:** add Update method for single TLD ([f7b3e30](https://github.com/jacaudi/nextdns-go/commit/f7b3e3022127e780602a5a44a81188bfce3af74e))

## [0.8.0](https://github.com/jacaudi/nextdns-go/compare/v0.7.0...v0.8.0) (2026-02-01)


### Features

* **allowlist:** add Add method for single entry ([8351444](https://github.com/jacaudi/nextdns-go/commit/835144474dd01333d17aa8ec08d65e422d5cda62))
* **denylist:** add Add method for single entry ([388f28f](https://github.com/jacaudi/nextdns-go/commit/388f28fc91234188d01c6d762069e436c685828e))
* **privacy-blocklists:** add Add method for single blocklist ([f245d74](https://github.com/jacaudi/nextdns-go/commit/f245d749ed295bf1d9ba95b00f4d8527a8b25410))
* **privacy-blocklists:** add Delete method for single blocklist ([ab3090c](https://github.com/jacaudi/nextdns-go/commit/ab3090ce6a932c71ee9c4e63e889cdd99848cf00))
* **privacy-blocklists:** add Update method for single blocklist ([e543fbf](https://github.com/jacaudi/nextdns-go/commit/e543fbf92fb6c017f73a4eec2ed6a60ca3441c03))


### Refactors

* **privacy-blocklists:** add ID path helper function ([bba9e2b](https://github.com/jacaudi/nextdns-go/commit/bba9e2b37d972dacf78807576ad1414ff35ebf8a))

## [0.7.0](https://github.com/jacaudi/nextdns-go/compare/v0.6.0...v0.7.0) (2026-02-01)


### Features

* **allowlist:** add Delete method for removing entries ([0f75bf3](https://github.com/jacaudi/nextdns-go/commit/0f75bf32a681ab703b06dcef25aeba0722c4702c))
* **denylist:** add Delete method for removing entries ([b4ac70f](https://github.com/jacaudi/nextdns-go/commit/b4ac70f4d9677b746bc9c542d9cac26cab79fa4f))


### Miscellaneous Chores

* add .worktrees to gitignore ([f7de545](https://github.com/jacaudi/nextdns-go/commit/f7de545c3c036bb6edb03e74268684dc1642dece))

## [0.6.0](https://github.com/jacaudi/nextdns-go/compare/v0.5.0...v0.6.0) (2026-02-01)


### Features

* **logs:** add logs types and response structures ([cc0fb23](https://github.com/jacaudi/nextdns-go/commit/cc0fb236e4cb2e2664d28a58f859e59d369a9e1d))
* **logs:** add LogsService interface and client integration ([97d9e6c](https://github.com/jacaudi/nextdns-go/commit/97d9e6c30092af97e9c1ceb86045a19855d0698a))
* **logs:** add request types for logs endpoints ([803daf9](https://github.com/jacaudi/nextdns-go/commit/803daf9348c4c7d851c7dec8b8311896e96169ac))
* **logs:** implement Clear endpoint ([e9cc37c](https://github.com/jacaudi/nextdns-go/commit/e9cc37ce42efa9d9ee25d1b5a626c05893968755))
* **logs:** implement Get endpoint ([3aaf5df](https://github.com/jacaudi/nextdns-go/commit/3aaf5df7e26a2a88c4d9b759d23b0008794d3843))


### Miscellaneous Chores

* add nolint directive and enable go mod tidy for renovate ([874a0ae](https://github.com/jacaudi/nextdns-go/commit/874a0ae887911d72d09a7fcc9b32184a7445a7e3))

## [0.5.0](https://github.com/jacaudi/nextdns-go/compare/v0.3.0...v0.5.0) (2026-02-01)


### Features

* **analytics:** add analytics types and response structures ([132f4ab](https://github.com/jacaudi/nextdns-go/commit/132f4abf89ff7d52c273eede5fbfcb413c4261af))
* **analytics:** add AnalyticsService interface and client integration ([cbd3740](https://github.com/jacaudi/nextdns-go/commit/cbd3740703a62b65646fd41b6e2cccbef752bcaa))
* **analytics:** add request types for analytics endpoints ([121356e](https://github.com/jacaudi/nextdns-go/commit/121356ec9777d59abac1b790d85f58db4e39fa5d))
* **analytics:** implement GetDestinations and GetDestinationsSeries endpoints ([38f8586](https://github.com/jacaudi/nextdns-go/commit/38f85860ba65cde30d0f9ad1464ed38ceff5d9dd))
* **analytics:** implement GetDevices and GetDevicesSeries endpoints ([8421c95](https://github.com/jacaudi/nextdns-go/commit/8421c95bb29a20564933b43e9dff286ae9d7a0fc))
* **analytics:** implement GetDomains and GetDomainsSeries endpoints ([75546f7](https://github.com/jacaudi/nextdns-go/commit/75546f70dfc08a481972051e64e5fd2c567b6963))
* **analytics:** implement GetStatus endpoint ([67c8a03](https://github.com/jacaudi/nextdns-go/commit/67c8a03cbf41e3ba0847fd8b4f524cc11d18cfa6))
* **analytics:** implement GetStatusSeries endpoint ([f46103f](https://github.com/jacaudi/nextdns-go/commit/f46103f46faf219baeb1c54384c264a5179f9e0f))
* **client:** add newRequestWithQuery for query parameter support ([22c4290](https://github.com/jacaudi/nextdns-go/commit/22c42900d0316896706dc24065000df262373c92))


### Miscellaneous Chores

* add docs/plans to gitignore ([1fc16a6](https://github.com/jacaudi/nextdns-go/commit/1fc16a65478e306130745c9db0103ee58d779f3c))
* add nolint directive for revive linter ([e4b5817](https://github.com/jacaudi/nextdns-go/commit/e4b5817bc16238d24df4863e32c8a0c3d669145c))

## [0.3.0](https://github.com/jacaudi/nextdns-go/compare/v0.4.0...v0.3.0) (2026-02-01)


### Features

* **errors:** add APIError type with basic Error method ([2d37237](https://github.com/jacaudi/nextdns-go/commit/2d3723732d2da070637753537f2f08a206dab1c8))
* **errors:** add APIError.Is() for error code matching ([f864474](https://github.com/jacaudi/nextdns-go/commit/f8644746e84bee86563333724c4e8ae1595e9492))
* **errors:** add Error.Unwrap() for Go 1.13+ error wrapping ([6315992](https://github.com/jacaudi/nextdns-go/commit/6315992d287b7f22c356b529eef201276d88dd12))
* **errors:** add helper functions IsNotFound, IsAuthError, IsDuplicateError, HasErrorCode ([7911bbd](https://github.com/jacaudi/nextdns-go/commit/7911bbdfa8e74293e366a5c6cd61bf02ca5508e7))
* **errors:** extend APIError.Error() to format detail and parameter ([662983d](https://github.com/jacaudi/nextdns-go/commit/662983d632ef364dd688cd2688041ff2d165da68))
* **errors:** improve Error.Error() formatting with separators and parameters ([1c31dd0](https://github.com/jacaudi/nextdns-go/commit/1c31dd0fb68f502aa167cc3056efcd07f2d2f90a))


### Miscellaneous Chores

* remove TODO comment for issue [#7](https://github.com/jacaudi/nextdns-go/issues/7) (implemented) ([4219472](https://github.com/jacaudi/nextdns-go/commit/4219472ed18ba130278c14caa74a77b28fe99db1))

## [0.4.0](https://github.com/jacaudi/nextdns-go/compare/v0.2.0...v0.4.0) (2026-02-01)


### Documentation

* add credits to original author ([247d51f](https://github.com/jacaudi/nextdns-go/commit/247d51f4f46c7b2ef93f914072089bf5e9f82c28))
* create issues for TODOs and update documentation ([ba1da82](https://github.com/jacaudi/nextdns-go/commit/ba1da8241f5844094047b011ed4caa0f43078ce4))


### Miscellaneous Chores

* add .private-journal/ to gitignore ([d384932](https://github.com/jacaudi/nextdns-go/commit/d38493248adbf5e799d5d6911baff212093e6e23))
* **deps:** update actions/setup-go digest to a5f9b05 ([b057cf0](https://github.com/jacaudi/nextdns-go/commit/b057cf0b01ca26289f69b4d1c1f9f598d599d0ed))
* **deps:** update jacaudi/github-actions action to v0.7.0 ([5e6af96](https://github.com/jacaudi/nextdns-go/commit/5e6af965611fb853b5de90a8471044beda4e17b9))
* remove uplift configuration ([550af3a](https://github.com/jacaudi/nextdns-go/commit/550af3a098a2ce0a1bfe16e184b6a07077941470))

## 0.2.0 (2026-01-23)


### ⚠ BREAKING CHANGES

* Module path changed from github.com/amalucelli/nextdns-go to github.com/jacaudi/nextdns-go. Users must update their import statements and go.mod dependencies to use the new module path.
* functions that returns a list of objects should use "List" instead of "Get"

### Features

* add automated release workflow with uplift ([e7bc613](https://github.com/jacaudi/nextdns-go/commit/e7bc613f637ba7f9607c9dd0ef63d2c3df7ed4b0))
* add github actions for ci ([#1](https://github.com/jacaudi/nextdns-go/issues/1)) ([0c781e4](https://github.com/jacaudi/nextdns-go/commit/0c781e46ba9e1f220e990f121bae6db518351023))
* add golangci ([f2b03e1](https://github.com/jacaudi/nextdns-go/commit/f2b03e1340f5062342893c02cc624f1a0f534f8b))
* add goreleaser ([09a9f94](https://github.com/jacaudi/nextdns-go/commit/09a9f94031e509e59a41e77c9d652d612c37722e))
* add initial client ([47d417a](https://github.com/jacaudi/nextdns-go/commit/47d417a01ccd860aece2a7cf854fb90881ac4247))
* add makefile ([b5d3ca2](https://github.com/jacaudi/nextdns-go/commit/b5d3ca240a8181a5d0abf08a95bb5fa68e5380d5))
* add more linter ([b6566e3](https://github.com/jacaudi/nextdns-go/commit/b6566e3e3089ab5183e0801e2b2dbd1ea5ce1b2e))
* add parental control recreation times ([389646b](https://github.com/jacaudi/nextdns-go/commit/389646b410ca7e52aa7587a0968187fa1d5543b2))
* add recreation field to parental control ([d0361cf](https://github.com/jacaudi/nextdns-go/commit/d0361cf2ab7332d1fcccc47a7f1232161fb08763))
* add service for profiles ([f3256e4](https://github.com/jacaudi/nextdns-go/commit/f3256e48748750d851cb4542a90e36e7c4085b86))
* add unit tests for the allow and deny lists ([fccf246](https://github.com/jacaudi/nextdns-go/commit/fccf24625cb4d88452b9753ec107b1432403644d))
* adds setup part of the profile ([869d2a1](https://github.com/jacaudi/nextdns-go/commit/869d2a1867d96be57f44e66ce066cdb10180f5a5))
* better debug logs ([15c1a36](https://github.com/jacaudi/nextdns-go/commit/15c1a36b5157346470996477c5156c7c337bf449))
* better debug msgs ([82a2d40](https://github.com/jacaudi/nextdns-go/commit/82a2d40ca2ba49950cd19b9c0ea21753722dd2fa))
* big refactor, adding all missing endpoints ([b6c4060](https://github.com/jacaudi/nextdns-go/commit/b6c4060d919b67cfa8fae67c8e7a392e05cdb7ae))
* improve debug msgs ([801763f](https://github.com/jacaudi/nextdns-go/commit/801763f58aa152afcd46ff9f654a02acf397ebf4))
* migrate repository from amalucelli to jacaudi ([1b7d06b](https://github.com/jacaudi/nextdns-go/commit/1b7d06b6146341e2067e0ac31b7de4156d2e1588))
* move all object params to the request type ([ebbf5f6](https://github.com/jacaudi/nextdns-go/commit/ebbf5f66147eca08fbbf1301b088ce9239a23cd2))
* re-implemented the rewrite api ([5be49cc](https://github.com/jacaudi/nextdns-go/commit/5be49cc2f450ae102b32389af125bb141f19f551))
* rename get to list functions ([d11fea3](https://github.com/jacaudi/nextdns-go/commit/d11fea3e85e89249dbbff11545343976e93a64c7))
* rename patch to update ([a975b9a](https://github.com/jacaudi/nextdns-go/commit/a975b9a799d7bcf032574d1c70f47ba6ef6a8827))
* replace `github.com/pkg/errors` with builtin errors ([#3](https://github.com/jacaudi/nextdns-go/issues/3)) ([69520b6](https://github.com/jacaudi/nextdns-go/commit/69520b61d226dacf354a817c07f6e0fedf27c904))
* support for rewrites api ([42aa57b](https://github.com/jacaudi/nextdns-go/commit/42aa57be633ffd150cf44b7419f6dcff962c966e))
* support setup api ([#2](https://github.com/jacaudi/nextdns-go/issues/2)) ([7206022](https://github.com/jacaudi/nextdns-go/commit/7206022a668edc9d47db57b43104fe7edfa0e306))
* supports the ddns block ([7ec3ac3](https://github.com/jacaudi/nextdns-go/commit/7ec3ac37a2d5f34506bb8c97feeaf6c48eecafd5))


### Bug Fixes

* add missing service on the client ([f63b943](https://github.com/jacaudi/nextdns-go/commit/f63b9431f1aacb6e8349683498731114414c708a))
* add required permissions for semantic-release workflow ([f4bdf79](https://github.com/jacaudi/nextdns-go/commit/f4bdf7919d2705b90413458563d4f0ba40442959))
* allow and deny responses for create and update ([e961a8e](https://github.com/jacaudi/nextdns-go/commit/e961a8e08366565fc1acb79e863aafa7fa0d80b1))
* enable depguard ([cff59cb](https://github.com/jacaudi/nextdns-go/commit/cff59cb4ed8dc527db666aeeddece1be7d02e7cc))
* golangci lints ([6212d99](https://github.com/jacaudi/nextdns-go/commit/6212d99f73fba028b06ca4443d4a7237bcd8feca))
* json field for block page settings ([471b7d2](https://github.com/jacaudi/nextdns-go/commit/471b7d25f5f70dd105b823151676d1a84bee80b4))
* move user agent to the request func ([4abc1c9](https://github.com/jacaudi/nextdns-go/commit/4abc1c9feeda600d4cdaa4785b737c117b5e8c7c))
* resolve all golangci-lint v2 errors ([#6](https://github.com/jacaudi/nextdns-go/issues/6)) ([926b811](https://github.com/jacaudi/nextdns-go/commit/926b811b4e68bd8734697950bfd373e9aa675a88))
* simple string ([9ab7d51](https://github.com/jacaudi/nextdns-go/commit/9ab7d51bc87cb27c5843253f2e0b5b849dfabfd1))
* update golangci-lint config to v2 format ([8c6e022](https://github.com/jacaudi/nextdns-go/commit/8c6e022a7f989142ef826988e1bb040819913439))


### Miscellaneous Chores

* add more helpers ([293c619](https://github.com/jacaudi/nextdns-go/commit/293c619fc85f709a439d4a6d2263f42cbd838372))
* better example ([44b0903](https://github.com/jacaudi/nextdns-go/commit/44b09031e4fc70b1c2787b5055e5993c10d3f0c6))
* better godocs ([6c2b8d2](https://github.com/jacaudi/nextdns-go/commit/6c2b8d2b1c092db8cedbd9a9ba234a34fd98006f))
* comment example ([2164eee](https://github.com/jacaudi/nextdns-go/commit/2164eee259410d02299ff5a0101f46d207dcf2fa))
* **deps:** update actions/setup-go digest to 7a3fe6c ([#2](https://github.com/jacaudi/nextdns-go/issues/2)) ([d0e8652](https://github.com/jacaudi/nextdns-go/commit/d0e8652ecb36ee4854667e127bd37739616baafb))
* **deps:** update module github.com/matryer/is to v1.4.1 ([#4](https://github.com/jacaudi/nextdns-go/issues/4)) ([bea6d0b](https://github.com/jacaudi/nextdns-go/commit/bea6d0bf8602718ce486609a913d63f9d02f5cbb))
* exported err ([da2c26e](https://github.com/jacaudi/nextdns-go/commit/da2c26e3fe54be41b2308a34ef3440edee44d5ee))
* gitignore ([87838b7](https://github.com/jacaudi/nextdns-go/commit/87838b7b68434453cf2865d126e6574e1d2a5b3b))
* go mod ([ad67c32](https://github.com/jacaudi/nextdns-go/commit/ad67c326412716b879a3584205bea50b54547288))
* license ([d4ab13f](https://github.com/jacaudi/nextdns-go/commit/d4ab13fa4cb639173d67ab7f712272763590e2fc))
* more examples ([a35c169](https://github.com/jacaudi/nextdns-go/commit/a35c1698576b570fe61c663aae3b936e9616ddcd))
* more linters ([8e2d70b](https://github.com/jacaudi/nextdns-go/commit/8e2d70bed6a176cb1e5e70d023368ee9d85eb09a))
* stop using ioutil ([c23fbb3](https://github.com/jacaudi/nextdns-go/commit/c23fbb310dc5b6cd5fc03c12db8088415dec66a3))
* upgrade github-actions workflows to v0.2.0 ([a26bc63](https://github.com/jacaudi/nextdns-go/commit/a26bc634b14377ed0ea0a5d7199cdf054b3deb64))
* use fake id ([052018e](https://github.com/jacaudi/nextdns-go/commit/052018e7d8a8eb9c685fa8cb250bc77d7dc52c27))
* use lib http codes ([4766d06](https://github.com/jacaudi/nextdns-go/commit/4766d060f95a582eb0c22de514c1dd67de18fd6b))
* what's supported ([9d9d7d8](https://github.com/jacaudi/nextdns-go/commit/9d9d7d8ab5cd898b764d0b57b12555e66a5ba418))
