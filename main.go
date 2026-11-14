package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

var BaseUrl = envOr("MOVIE_BASE_URL", "https://homeworksite.site")

const maxRange = 100_000

func main() {
	httpAddr := envOr("HTTP_ADDR", ":8080")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /load-movies", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_form", "Failed to parse request parameters. Check the data format")
			return
		}
		from, err := strconv.Atoi(r.Form.Get("from"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_argument", "The \"from\" argument must be a natural number")
			return
		}
		to, err := strconv.Atoi(r.Form.Get("to"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_argument", "The \"to\" argument must be a non-negative integer")
			return
		}
		if from < 1 {
			writeError(w, http.StatusBadRequest, "invalid_argument", "The value of the from argument is a positive integer")
			return
		}
		if from > to {
			writeError(w, http.StatusBadRequest, "invalid_argument", "The value of the \"from\" argument cannot be greater than the value of the \"to\" argument")
			return
		}
		if to-from >= maxRange {
			writeError(w, http.StatusBadRequest, "range_too_large", fmt.Sprintf("the range must not exceed %d movies", maxRange))
			return
		}

		numberOfSeconds := (to - from + 1) * 2
		if numberOfSeconds < 40 {
			numberOfSeconds = 40
		}
		if numberOfSeconds > 3_600 {
			numberOfSeconds = 3_600
		}
		timer := time.Duration(numberOfSeconds) * time.Second
		ctx, cancel := context.WithTimeout(r.Context(), timer)
		defer cancel()

		movies, failed := loadMoviesRange(ctx, from, to)
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			writeError(w, http.StatusGatewayTimeout, "upstream_timeout", fmt.Sprintf("the total request time to the stand exceeded %d seconds", numberOfSeconds))
		case errors.Is(ctx.Err(), context.Canceled):
			return
		case ctx.Err() == nil:
			writeMovies(w, movies, failed)
		}
	})

	mux.HandleFunc("GET /last-movie", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_form", "Failed to parse request parameters. Check the data format")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		lastMovie, err := findLastID(ctx)
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			return
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			writeError(w, http.StatusGatewayTimeout, "upstream_timeout", "the total request time to the stand exceeded 60 seconds")
			return
		case errors.Is(err, ErrorNotFound):
			writeError(w, http.StatusNotFound, "directory_is_empty", "there are no movies on the server")
			return
		case err != nil:
			writeError(w, http.StatusBadGateway, "upstream_error", "failed to query the movie stand")
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(lastMovie)
	})

	http.ListenAndServe(httpAddr, mux)
}

func envOr(name, value string) string {
	v, ok := os.LookupEnv(name)
	if !ok {
		return value
	}
	return v
}
