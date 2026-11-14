package main

import (
	"context"
	"errors"
	"net/http"
	"time"
)

func findLastID(ctx context.Context) (Movie, error) {
	client := &http.Client{Timeout: 5 * time.Second}

	lowerBound := 1
	upperBound, err := searchUpperBounds(ctx, lowerBound, client)
	if err != nil {
		return Movie{}, err
	}
	lowerBound = upperBound / 2

	return binarySearchLastId(ctx, lowerBound, upperBound, client)
}

func searchUpperBounds(ctx context.Context, upperBound int, client *http.Client) (int, error) {
	_, err := fetchMovie(ctx, upperBound, client)
	if upperBound == 1 && err != nil {
		return 0, err
	}
	if err != nil && !errors.Is(err, ErrorNotFound) {
		return 0, err
	}
	if err == nil {
		return searchUpperBounds(ctx, upperBound*2, client)
	}
	return upperBound, nil
}

func binarySearchLastId(ctx context.Context, lowerBound, upperBound int, client *http.Client) (Movie, error) {
	if upperBound-lowerBound == 1 {
		return fetchMovie(ctx, lowerBound, client)
	}
	middle := lowerBound + (upperBound-lowerBound)/2
	_, err := fetchMovie(ctx, middle, client)
	if err != nil && !errors.Is(err, ErrorNotFound) {
		return Movie{}, err
	}
	if err == nil {
		return binarySearchLastId(ctx, middle, upperBound, client)
	}
	return binarySearchLastId(ctx, lowerBound, middle, client)
}
