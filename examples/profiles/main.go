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
		logger.Error("profiles failed", "err", err) //nolint:forbidigo // example command: the single exit point reports the error
		os.Exit(1)
	}
}

func run(_ *slog.Logger) error {
	apiKey := os.Getenv("NEXTDNS_API_KEY")
	if apiKey == "" {
		return errors.New("NEXTDNS_API_KEY must be set")
	}

	client, err := nextdns.New(nextdns.Secret(apiKey))
	if err != nil {
		return fmt.Errorf("client init: %w", err)
	}

	ctx := context.Background()

	// List existing profiles.
	list, err := client.Profiles.List(ctx, &nextdns.ListProfileRequest{})
	if err != nil {
		return fmt.Errorf("list profiles: %w", err)
	}
	fmt.Printf("Existing profiles (%d):\n", len(list.Profiles))
	for _, p := range list.Profiles {
		fmt.Printf("  %s — %s\n", p.ID, p.Name)
	}

	// Create a new profile (CAUTION: this affects your real account).
	created, err := client.Profiles.Create(ctx, &nextdns.CreateProfileRequest{
		Name: new("nextdns-go example"),
	})
	if err != nil {
		return fmt.Errorf("create profile: %w", err)
	}
	fmt.Printf("\nCreated profile %s\n", created)

	// Get details on the new profile. The returned *Profile has ID populated.
	profile, err := client.Profiles.Get(ctx, &nextdns.GetProfileRequest{ProfileID: created})
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}
	var name string
	if profile.Name != nil {
		name = *profile.Name
	}
	fmt.Printf("Profile name: %s (fingerprint %s)\n", name, profile.Fingerprint)

	// Get → mutate → Update. Update never sends the read-only fields
	// (id, fingerprint, setup) of the *Profile returned from Get.
	profile.Name = new("nextdns-go example (updated)")
	err = client.Profiles.Update(ctx, &nextdns.UpdateProfileRequest{
		ProfileID: created,
		Profile:   profile,
	})
	if err != nil {
		// Branch on the typed *nextdns.Error to react to specific failure modes.
		if apiErr, ok := errors.AsType[*nextdns.Error](err); ok {
			return fmt.Errorf("update profile (%s): %w", apiErr.Type, err)
		}
		return fmt.Errorf("update profile: %w", err)
	}
	fmt.Println("Profile updated")

	// Delete the profile we just created.
	err = client.Profiles.Delete(ctx, &nextdns.DeleteProfileRequest{ProfileID: created})
	if err != nil {
		return fmt.Errorf("delete profile: %w", err)
	}
	fmt.Println("Profile deleted")
	return nil
}
