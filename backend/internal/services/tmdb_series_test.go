package services

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"fimuver/internal/config"
)

func TestTMDBSearchSeriesUsesAPIKeyAndMapsResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("api_key"); got != "test-api-key" {
			t.Errorf("unexpected API key %q", got)
		}
		if r.URL.Path != "/search/tv" || r.URL.Query().Get("query") != "dark" {
			t.Errorf("unexpected request URL %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"results":[{"id":123,"name":"Dark","overview":"A mystery","first_air_date":"2017-12-01","poster_path":"/dark.jpg"}]}`))
	}))
	defer server.Close()

	client := NewTMDBClient(&config.TMDBConfig{
		TmdbApiKey:   "test-api-key",
		BaseURL:      server.URL,
		ImageBaseURL: "https://image.example/w500",
	})
	results, err := client.SearchSeries("dark")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("want 1 result, got %d", len(results))
	}
	got := results[0]
	if got.ID != 123 || got.TmdbID != "123" || got.Name != "Dark" || got.Year != 2017 {
		t.Errorf("unexpected series mapping: %+v", got)
	}
	if got.ImageURL != "https://image.example/w500/dark.jpg" || got.Type != "series" {
		t.Errorf("unexpected series artwork/type: %+v", got)
	}
}
