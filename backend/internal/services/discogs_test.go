package services

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"fimuver/internal/config"
)

func TestDiscogsSearchSendsTokenInAuthorizationHeader(t *testing.T) {
	const token = "test-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Discogs token="+token {
			t.Errorf("unexpected authorization header %q", got)
		}
		if got := r.URL.Query().Get("token"); got != "" {
			t.Errorf("token must not be sent in URL query, got %q", got)
		}
		if r.URL.Query().Get("q") != "album" {
			t.Errorf("unexpected search query %q", r.URL.Query().Get("q"))
		}
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer server.Close()

	client := NewDiscogsClient(&config.DiscogsConfig{
		Token:     token,
		BaseURL:   server.URL,
		UserAgent: "FiMuVer-test",
	})
	if _, err := client.SearchReleases("album"); err != nil {
		t.Fatal(err)
	}
}
