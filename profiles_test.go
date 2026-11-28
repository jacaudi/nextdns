package nextdns

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matryer/is"
)

func TestProfilesList(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles")
		c.Equal(r.URL.Query().Get("cursor"), "")

		w.WriteHeader(http.StatusOK)
		// Live shape: each entry carries role, and there is no meta key.
		resp := `{"data": [{"id": "abc123", "fingerprint": "fp123", "role": "owner", "name": "Profile 1"}]}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	response, err := client.Profiles.List(ctx, &ListProfileRequest{})

	c.NoErr(err)
	c.Equal(len(response.Profiles), 1)
	c.Equal(response.Profiles[0].ID, "abc123")
	c.Equal(response.Profiles[0].Name, "Profile 1")
	c.Equal(response.Profiles[0].Role, ProfileRoleOwner)
	c.Equal(response.Cursor, "") // /profiles is not paginated
}

func TestProfilesListWithCursor(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles")
		c.Equal(r.URL.Query().Get("cursor"), "page2_cursor")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": [{"id": "def456", "fingerprint": "fp456", "role": "owner", "name": "Profile 2"}]}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	response, err := client.Profiles.List(ctx, &ListProfileRequest{
		Cursor: "page2_cursor",
	})

	c.NoErr(err)
	c.Equal(len(response.Profiles), 1)
	c.Equal(response.Profiles[0].ID, "def456")
	c.Equal(response.Cursor, "") // Empty cursor means no more pages
}

func TestProfilesGet(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"name": "My Profile", "fingerprint": "fp04d207c439ee4858"}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	profile, err := client.Profiles.Get(ctx, &GetProfileRequest{ProfileID: "abc123"})

	c.NoErr(err)
	c.Equal(profile.Name, "My Profile")
	c.Equal(profile.Fingerprint, "fp04d207c439ee4858")
}

func TestProfilesListNilRequest(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": []}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	response, err := client.Profiles.List(ctx, nil)

	c.NoErr(err)
	c.Equal(len(response.Profiles), 0)
	c.Equal(response.Cursor, "")
}

func TestProfilesGetReturnsID(t *testing.T) {
	c := is.New(t)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.Equal(r.Method, "GET")
		c.Equal(r.URL.Path, "/profiles/abc123")

		w.WriteHeader(http.StatusOK)
		resp := `{"data": {"id": "abc123", "name": "My Profile", "fingerprint": "fp04d207c439ee4858"}}`
		_, err := w.Write([]byte(resp))
		c.NoErr(err)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	ctx := context.Background()
	profile, err := client.Profiles.Get(ctx, &GetProfileRequest{ProfileID: "abc123"})

	c.NoErr(err)
	c.Equal(profile.ID, "abc123")
	c.Equal(profile.Name, "My Profile")
}

func TestProfilesUpdateOmitsIDFromBody(t *testing.T) {
	c := is.New(t)

	var bodyKeys map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &bodyKeys)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer ts.Close()

	client, err := New("k", WithBaseURL(ts.URL))
	c.NoErr(err)

	// Get-mutate-Update pattern: ID is populated from a previous Get.
	err = client.Profiles.Update(context.Background(), &UpdateProfileRequest{
		ProfileID: "abc",
		Profile: &Profile{
			ID:   "abc", // populated by Get
			Name: "new",
		},
	})
	c.NoErr(err)

	_, hasID := bodyKeys["id"]
	c.True(!hasID) // body must NOT contain "id"
}
