# Logs example

Demonstrates the three log access patterns:

- `query` — paginated query against `/logs`
- `download` — fetch the full CSV archive
- `stream` — real-time SSE stream

## Run

From the repository root:

```bash
NEXTDNS_API_KEY=... NEXTDNS_PROFILE_ID=abc123 go run ./examples/logs query
NEXTDNS_API_KEY=... NEXTDNS_PROFILE_ID=abc123 go run ./examples/logs download
NEXTDNS_API_KEY=... NEXTDNS_PROFILE_ID=abc123 go run ./examples/logs stream
```
