package httpapi

import (
	"GO_education/internal/movie"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	svc *movie.Service
}

func NewHandler(svc *movie.Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (hand *Handler) LoadMovies(w http.ResponseWriter, r *http.Request) {
	params, code, message := parseRange(r)
	if code != allGood {
		writeError(w, http.StatusBadRequest, code, message)
		return
	}

	maxTime := movie.CalculateMaxTime(params.from, params.to)
	ctx, cancel := context.WithTimeout(r.Context(), maxTime)
	defer cancel()

	movies, fails := hand.svc.LoadRange(ctx, params.from, params.to)

	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		if len(movies) > 0 {
			writeMovies(w, movies, fails)
		} else {
			writeError(w, http.StatusGatewayTimeout, "upstream_timeout", "the total request time to the stand exceeded the limit")
		}
		return
	}

	writeMovies(w, movies, fails)
}

func (hand *Handler) LastID(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_form", "Failed to parse request parameters. Check the data format")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), movie.LastIDMaxTime)
	defer cancel()

	lastMovie, err := hand.svc.LastID(ctx)

	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "upstream_timeout", "the total request time to the stand exceeded 60 seconds")
		return
	case errors.Is(err, movie.ErrNotFound):
		writeError(w, http.StatusNotFound, "directory_is_empty", "there are no movies on the server")
		return
	case err != nil:
		writeError(w, http.StatusBadGateway, "upstream_error", "failed to query the movie stand")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lastMovie)
}
