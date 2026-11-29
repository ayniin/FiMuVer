package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fimuver/internal/config"
)

const tmdbImageBaseURL = "https://image.tmdb.org/t/p/w342"

type TMDBClient struct {
	token        string
	apiKey       string
	baseURL      string
	imageBaseURL string
	client       *http.Client
}

type TMDBSearchResult struct {
	ID       int    `json:"id"`
	TmdbID   string `json:"tmdb_id"`
	Name     string `json:"name"`
	Overview string `json:"overview"`
	Year     int    `json:"year"`
	ImageURL string `json:"image_url"`
	Type     string `json:"type"`
}

type tmdbSearchResponse struct {
	Results []struct {
		ID           int    `json:"id"`
		Title        string `json:"title"`
		Name         string `json:"name"`
		Overview     string `json:"overview"`
		ReleaseDate  string `json:"release_date"`
		FirstAirDate string `json:"first_air_date"`
		PosterPath   string `json:"poster_path"`
	} `json:"results"`
}

func NewTMDBClient(cfg *config.TMDBConfig) *TMDBClient {
	return &TMDBClient{
		token:        cfg.Token,
		apiKey:       cfg.TmdbApiKey,
		baseURL:      cfg.BaseURL,
		imageBaseURL: cfg.ImageBaseURL,
		client:       &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *TMDBClient) get(path string, out any) error {
	requestURL := strings.TrimRight(c.baseURL, "/") + path
	if c.token == "" && c.apiKey != "" {
		parsedURL, err := url.Parse(requestURL)
		if err != nil {
			return fmt.Errorf("error creating tmdb request: %v", err)
		}
		query := parsedURL.Query()
		query.Set("api_key", c.apiKey)
		parsedURL.RawQuery = query.Encode()
		requestURL = parsedURL.String()
	}

	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("error creating tmdb request: %v", err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("error while tmdb request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tmdb request failed with status: %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("error decoding tmdb response: %v", err)
	}
	return nil
}

func (c *TMDBClient) ImdbID(tmdbID string) (string, error) {
	var raw struct {
		ImdbID string `json:"imdb_id"`
	}
	if err := c.get("/movie/"+url.PathEscape(tmdbID)+"/external_ids", &raw); err != nil {
		return "", err
	}
	return raw.ImdbID, nil
}

func (c *TMDBClient) SearchMovies(query string) ([]TMDBSearchResult, error) {
	return c.search("/search/movie", query, "movie")
}

func (c *TMDBClient) SearchSeries(query string) ([]TMDBSearchResult, error) {
	return c.search("/search/tv", query, "series")
}

func (c *TMDBClient) search(endpoint, query, mediaType string) ([]TMDBSearchResult, error) {
	var raw tmdbSearchResponse
	path := fmt.Sprintf("%s?query=%s&language=de-DE", endpoint, url.QueryEscape(query))
	if err := c.get(path, &raw); err != nil {
		return nil, err
	}

	imageBaseURL := c.imageBaseURL
	if imageBaseURL == "" {
		imageBaseURL = tmdbImageBaseURL
	}
	imageBaseURL = strings.TrimRight(imageBaseURL, "/")

	results := make([]TMDBSearchResult, 0, len(raw.Results))
	for _, result := range raw.Results {
		name := result.Title
		date := result.ReleaseDate
		if mediaType == "series" {
			name = result.Name
			date = result.FirstAirDate
		}

		year := 0
		if len(date) >= 4 {
			year, _ = strconv.Atoi(date[:4])
		}

		imageURL := ""
		if result.PosterPath != "" {
			imageURL = imageBaseURL + result.PosterPath
		}

		results = append(results, TMDBSearchResult{
			ID:       result.ID,
			TmdbID:   strconv.Itoa(result.ID),
			Name:     name,
			Overview: result.Overview,
			Year:     year,
			ImageURL: imageURL,
			Type:     mediaType,
		})
	}
	return results, nil
}
