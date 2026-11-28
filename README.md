# nextdns

Unofficial Go SDK for the NextDNS API — not affiliated with NextDNS. The official NextDNS CLI is `github.com/nextdns/nextdns`.

## Quick Start

⚠️ This changes the profile's security settings; use a test profile via `NEXTDNS_PROFILE_ID`.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jacaudi/nextdns"
)

func main() {
	client, err := nextdns.New(nextdns.Secret(os.Getenv("NEXTDNS_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	list, err := client.Profiles.List(ctx, &nextdns.ListProfileRequest{})
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range list.Profiles {
		fmt.Println(p.ID, p.Name)
	}

	// Nil fields are not sent, so every other security setting keeps its value.
	err = client.Security.Update(ctx, &nextdns.UpdateSecurityRequest{
		ProfileID: os.Getenv("NEXTDNS_PROFILE_ID"),
		Security:  &nextdns.Security{AIThreatDetection: new(true)},
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

## Prerequisites

- The module requires Go 1.27 or newer.
- A NextDNS API key from https://my.nextdns.io/account.

## Examples

Runnable examples in [`examples/`](./examples/), run from the repository root with `go run ./examples/<name>`:

- [`examples/profiles/`](./examples/profiles/) — list, create, update, delete a profile
- [`examples/denylist/`](./examples/denylist/) — manage a profile's denylist
- [`examples/analytics/`](./examples/analytics/) — query analytics and a time series
- [`examples/logs/`](./examples/logs/) — query, download and stream DNS logs

## Architecture

```
nextdns.Client                one package, github.com/jacaudi/nextdns
├── Profiles, Settings, …     *XxxService fields, one per API area
├── Analytics                 rows typed per family: AnalyticsResponse[T]
└── Logs                      Get, Clear, Download, DownloadURL, Stream (iter.Seq2)
```

- **Concrete services.** Each area is a `*XxxService` field on `Client`. To fake one, declare the interface you need in your own package.
- **Pointer fields.** Writable fields are pointers (`new(true)`); a nil field is not sent, so `Update` keeps the server's value and `Create` applies its default. Read-only fields are stripped from a copy before sending; your value is never modified.
- **Errors.** Each error names its operation, method and path. Branch with `errors.Is` on `ErrNotFound`, `ErrUnauthorized` and `ErrDuplicate`; `ErrInvalidRequest` marks a request rejected before sending.

| Area | Coverage |
|---|---|
| Profiles | list, get, create, update, delete |
| Settings | settings, logs, block page, performance |
| Security | settings, TLDs |
| Privacy | settings, blocklists, natives |
| Parental Control | settings, services, categories |
| Allowlist / Denylist | list, create, add, update, delete |
| Rewrites | list, create, delete |
| Setup / Setup Linked IP | get, update DDNS |
| Analytics | status, domains, queryTypes, reasons, ips, dnssec, encryption, ipVersions, protocols, destination countries, destination companies, devices; each with a series variant except domains (the API has none) |
| Logs | get, clear, download, downloadURL, stream (SSE) |

## Installation

```bash
go get github.com/jacaudi/nextdns
```

```go
import "github.com/jacaudi/nextdns"
```

Upgrading from v0.x: see [`docs/migrating.md`](./docs/migrating.md).

## Contributing

See [`CONTRIBUTING.md`](./CONTRIBUTING.md) for development setup and guidelines.

## Documentation

- API reference: [pkg.go.dev](https://pkg.go.dev/github.com/jacaudi/nextdns)
- [`docs/migrating.md`](./docs/migrating.md) — v0.x → v1 migration guide
- [`docs/workflow.md`](./docs/workflow.md) — release workflow, Conventional Commits, troubleshooting

## License

MIT — see [`LICENSE.md`](./LICENSE.md).
