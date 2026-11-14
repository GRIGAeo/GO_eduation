package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type Movie struct {
	ID       int    `json:"id"`
	Year     int    `json:"year"`
	Title    string `json:"title"`
	Director string `json:"director"`
}

var ErrorNotFound = errors.New("movie not found")

func fetchMovie(ctx context.Context, id int, client *http.Client) (Movie, error) {
	url := fmt.Sprintf(BaseUrl+"/%d/info.0.json", id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Movie{}, fmt.Errorf("error: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return Movie{}, fmt.Errorf("error: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Movie{}, fmt.Errorf("HTTP status: %d, error: %w", resp.StatusCode, ErrorNotFound)
	default:
		return Movie{}, fmt.Errorf("HTTP status: %d", resp.StatusCode)
	}

	var m = Movie{}
	err = json.NewDecoder(resp.Body).Decode(&m)
	if err != nil {
		return Movie{}, fmt.Errorf("error: %w", err)
	}
	return m, nil
}
