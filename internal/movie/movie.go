package movie

import (
	"errors"
)

type Movie struct {
	ID       int    `json:"id"`
	Year     int    `json:"year"`
	Title    string `json:"title"`
	Director string `json:"director"`
}

type Fail struct {
	ID   int
	Code string
}

var ErrNotFound = errors.New("movie not found")
