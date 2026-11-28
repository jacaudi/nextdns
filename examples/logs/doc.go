// Logs queries, downloads or streams a profile's DNS logs. It reads
// NEXTDNS_API_KEY and NEXTDNS_PROFILE_ID, and NEXTDNS_DEBUG=1 turns on the
// SDK's structured request and response logging at slog.LevelDebug;
// otherwise the SDK is silent.
//
// Run from the repository root:
//
//	NEXTDNS_API_KEY=... NEXTDNS_PROFILE_ID=abc123 go run ./examples/logs query
//	NEXTDNS_API_KEY=... NEXTDNS_PROFILE_ID=abc123 go run ./examples/logs download
//	NEXTDNS_API_KEY=... NEXTDNS_PROFILE_ID=abc123 go run ./examples/logs stream
package main
