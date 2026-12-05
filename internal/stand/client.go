package stand

import (
	"GO_education/internal/movie"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const perMovieTimeout = 5 * time.Second

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: perMovieTimeout},
	}
}

func (client *Client) FetchMovie(ctx context.Context, id int) (movie.Movie, error) {
	url := fmt.Sprintf(client.baseURL+"/%d/info.0.json", id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return movie.Movie{}, fmt.Errorf("movie %d: %w", id, err)
	}

	resp, err := client.http.Do(req)
	if err != nil {
		return movie.Movie{}, fmt.Errorf("movie %d: %w", id, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return movie.Movie{}, fmt.Errorf("movie %d: HTTP status: %d, error: %w", id, resp.StatusCode, movie.ErrNotFound)
	default:
		return movie.Movie{}, fmt.Errorf("movie %d: HTTP status: %d", id, resp.StatusCode)
	}

	var m = movie.Movie{}
	err = json.NewDecoder(resp.Body).Decode(&m)
	if err != nil {
		return movie.Movie{}, fmt.Errorf("movie %d: %w", id, err)
	}
	return m, nil

}
