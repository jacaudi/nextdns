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
		logger.Error("denylist failed", "err", err) //nolint:forbidigo // example command: the single exit point reports the error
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

	// Add a single entry.
	err = client.Denylist.Add(ctx, &nextdns.AddDenylistRequest{
		ProfileID: profileID,
		ID:        "example.com",
	})
	if err != nil {
		return fmt.Errorf("add denylist entry: %w", err)
	}
	fmt.Println("Added example.com to denylist")

	// List the denylist.
	entries, err := client.Denylist.List(ctx, &nextdns.ListDenylistRequest{ProfileID: profileID})
	if err != nil {
		return fmt.Errorf("list denylist: %w", err)
	}
	fmt.Printf("Denylist (%d entries):\n", len(entries))
	for _, e := range entries {
		fmt.Printf("  %s active=%v\n", e.ID, e.Active != nil && *e.Active)
	}

	// Disable the entry we just added.
	err = client.Denylist.Update(ctx, &nextdns.UpdateDenylistRequest{
		ProfileID: profileID,
		ID:        "example.com",
		Denylist:  &nextdns.DenylistEntry{Active: new(false)},
	})
	if err != nil {
		return fmt.Errorf("update denylist entry: %w", err)
	}
	fmt.Println("Disabled example.com")

	// Remove it.
	err = client.Denylist.Delete(ctx, &nextdns.DeleteDenylistRequest{
		ProfileID: profileID,
		ID:        "example.com",
	})
	if err != nil {
		return fmt.Errorf("delete denylist entry: %w", err)
	}
	fmt.Println("Removed example.com")
	return nil
}
