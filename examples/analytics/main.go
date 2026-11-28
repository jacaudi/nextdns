package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/jacaudi/nextdns"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(logger); err != nil {
		logger.Error("analytics failed", "err", err) //nolint:forbidigo // example command: the single exit point reports the error
		os.Exit(1)
	}
}

func run(_ *slog.Logger) error {
	apiKey := os.Getenv("NEXTDNS_API_KEY")
	profileID := os.Getenv("NEXTDNS_PROFILE_ID")
	if apiKey == "" || profileID == "" {
		return errors.New("NEXTDNS_API_KEY and NEXTDNS_PROFILE_ID must be set")
	}

	client, err := nextdns.New(nextdns.Secret(apiKey))
	if err != nil {
		return fmt.Errorf("client init: %w", err)
	}

	ctx := context.Background()

	// Past 24h status counts.
	status, err := client.Analytics.Status(ctx, &nextdns.GetAnalyticsRequest{
		ProfileID: profileID,
		Options:   &nextdns.AnalyticsOptions{From: "-24h"},
	})
	if err != nil {
		return fmt.Errorf("get status: %w", err)
	}
	fmt.Println("Status counts (last 24h):")
	for _, e := range status.Data {
		fmt.Printf("  %s — %d\n", e.Status, e.Queries)
	}

	// Hourly status time series.
	series, err := client.Analytics.StatusSeries(ctx, &nextdns.GetAnalyticsTimeSeriesRequest{
		ProfileID: profileID,
		Options:   &nextdns.AnalyticsTimeSeriesOptions{From: "-24h", Interval: "1h"},
	})
	if err != nil {
		return fmt.Errorf("get status series: %w", err)
	}
	fmt.Printf("\nStatus series (%d buckets, %ds interval):\n", len(series.Series.Times), series.Series.Interval)
	for _, e := range series.Data {
		fmt.Printf("  %s: %v\n", e.Status, e.Queries)
	}
	return nil
}
