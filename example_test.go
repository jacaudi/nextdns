package nextdns_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/jacaudi/nextdns"
)

// serve starts a test server that answers every request with status and body.
func serve(status int, body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
}

func ExampleNew() {
	ts := serve(http.StatusOK, `{}`)
	defer ts.Close()

	if _, err := nextdns.New(nextdns.Secret("key"), nextdns.WithBaseURL(ts.URL)); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("client ready")
	// Output: client ready
}

func ExampleProfilesService_List() {
	ts := serve(http.StatusOK, `{"data":[{"id":"abc123","fingerprint":"fp0","role":"owner","name":"Home"}]}`)
	defer ts.Close()

	client, err := nextdns.New(nextdns.Secret("key"), nextdns.WithBaseURL(ts.URL))
	if err != nil {
		fmt.Println(err)
		return
	}
	list, err := client.Profiles.List(context.Background(), &nextdns.ListProfileRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, p := range list.Profiles {
		fmt.Println(p.ID, p.Name, p.Role)
	}
	// Output: abc123 Home owner
}

func ExampleLogsService_Stream() {
	ts := serve(http.StatusOK, "id: e1\ndata: {\"timestamp\":\"2026-11-28T00:00:00Z\",\"domain\":\"example.com\",\"root\":\"example.com\",\"encrypted\":true,\"protocol\":\"DNS-over-HTTPS\",\"device\":{\"id\":\"D1\",\"name\":\"Laptop\"},\"status\":\"blocked\",\"reasons\":[]}\n\n")
	defer ts.Close()

	client, err := nextdns.New(nextdns.Secret("key"), nextdns.WithBaseURL(ts.URL))
	if err != nil {
		fmt.Println(err)
		return
	}
	for entry, err := range client.Logs.Stream(context.Background(), &nextdns.StreamLogsRequest{ProfileID: "abc123"}) {
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(entry.ID, entry.Domain, entry.Status)
	}
	// Output: e1 example.com blocked
}

func Example_errors() {
	ts := serve(http.StatusNotFound, `{"errors":[{"code":"notFound"}]}`)
	defer ts.Close()

	client, err := nextdns.New(nextdns.Secret("key"), nextdns.WithBaseURL(ts.URL))
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err = client.Profiles.Get(context.Background(), &nextdns.GetProfileRequest{ProfileID: "abc123"})
	if errors.Is(err, nextdns.ErrNotFound) {
		fmt.Println("profile not found")
	}
	// Output: profile not found
}
