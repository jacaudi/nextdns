package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jacaudi/nextdns"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(); err != nil {
		logger.Error("logs failed", "err", err) //nolint:forbidigo // example command: the single exit point reports the error
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return errors.New("usage: logs <query|download|stream>")
	}
	apiKey := os.Getenv("NEXTDNS_API_KEY")
	profileID := os.Getenv("NEXTDNS_PROFILE_ID")
	if apiKey == "" || profileID == "" {
		return errors.New("NEXTDNS_API_KEY and NEXTDNS_PROFILE_ID must be set")
	}

	var opts []nextdns.ClientOption
	// WithLogger gates SDK request/response tracing on a slog handler;
	// the SDK only logs at slog.LevelDebug, so callers control verbosity
	// by choosing the handler's minimum level.
	if os.Getenv("NEXTDNS_DEBUG") == "1" {
		opts = append(opts, nextdns.WithLogger(
			slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug})),
		))
	}

	client, err := nextdns.New(nextdns.Secret(apiKey), opts...)
	if err != nil {
		return fmt.Errorf("client init: %w", err)
	}

	switch os.Args[1] {
	case "query":
		return queryLogs(client, profileID)
	case "download":
		return downloadLogs(client, profileID)
	case "stream":
		return streamLogs(client, profileID)
	default:
		return fmt.Errorf("unknown command %q", os.Args[1])
	}
}

func queryLogs(client *nextdns.Client, profileID string) error {
	resp, err := client.Logs.Get(context.Background(), &nextdns.GetLogsRequest{
		ProfileID: profileID,
		Options:   &nextdns.LogsQueryOptions{Limit: 10, From: "-1h"},
	})
	if err != nil {
		return fmt.Errorf("get logs: %w", err)
	}
	for _, e := range resp.Data {
		fmt.Printf("%s %s %s %q\n", e.Timestamp.Format("15:04:05"), e.Status, e.Protocol, e.Domain) // %q: a device chooses the name, so escape control bytes
	}
	return nil
}

func downloadLogs(client *nextdns.Client, profileID string) (err error) {
	body, err := client.Logs.Download(context.Background(), &nextdns.DownloadLogsRequest{ProfileID: profileID})
	if err != nil {
		return fmt.Errorf("download logs: %w", err)
	}
	defer func() { err = errors.Join(err, body.Close()) }()

	f, err := os.Create("logs.csv")
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()

	n, err := io.Copy(f, body)
	if err != nil {
		return fmt.Errorf("copy: %w", err)
	}
	fmt.Printf("Wrote %d bytes to logs.csv\n", n)
	return nil
}

func streamLogs(client *nextdns.Client, profileID string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	fmt.Println("Streaming logs — press Ctrl-C to stop.")
	var lastID string
	for entry, err := range client.Logs.Stream(ctx, &nextdns.StreamLogsRequest{
		ProfileID: profileID,
		LastID:    lastID,
	}) {
		if err != nil {
			if ctx.Err() != nil {
				return nil // Ctrl-C is the documented way to stop
			}
			return fmt.Errorf("stream (resume from id=%s): %w", lastID, err)
		}
		lastID = entry.ID
		fmt.Printf("%s %s %s %q\n", entry.Timestamp.Format("15:04:05"), entry.Status, entry.Protocol, entry.Domain) // %q: a device chooses the name, so escape control bytes
	}
	fmt.Printf("Stream ended (last id %s).\n", lastID)
	return nil
}
