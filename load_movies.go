package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	failNotFound   = "not_found"
	failTimeout    = "timeout"
	failUpstream   = "upstream"
	failBadPayload = "bad_payload"
)

type result struct {
	mov Movie
	id  int
	err error
}

type fail struct {
	id   int
	code string
}

func loadMoviesRange(ctx context.Context, from int, to int) ([]Movie, []fail) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	client := &http.Client{Timeout: 5 * time.Second}

	var wg sync.WaitGroup

	jobs := make(chan int)
	results := make(chan result)
	stop := make(chan struct{})
	var stopOnce sync.Once

	go func() {
		defer close(jobs)
		for id := from; id <= to; id++ {
			select {
			case jobs <- id:
			case <-stop:
				return
			case <-ctx.Done():
				return
			}
		}
	}()

	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				m, err := fetchMovie(ctx, id, client)
				select {
				case results <- result{mov: m, err: err, id: id}:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	capacity := to - from + 1
	if capacity > 1024 {
		capacity = 1024
	}
	movies := make([]Movie, 0, capacity)
	failed := make([]fail, 0)
	for r := range results {
		switch {
		case r.err == nil:
			movies = append(movies, Movie{ID: r.id, Title: r.mov.Title, Year: r.mov.Year, Director: r.mov.Director})
		case errors.Is(r.err, ErrorNotFound):
			failed = append(failed, fail{id: r.id, code: failNotFound})
			stopOnce.Do(func() {
				close(stop)
			})
		case r.err != nil:
			if code := failCode(r.err); code != "" {
				failed = append(failed, fail{id: r.id, code: code})
			}
		}
	}
	return movies, failed
}

func failCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.Canceled):
		return ""
	case errors.Is(err, context.DeadlineExceeded):
		return failTimeout
	case errors.Is(err, ErrorNotFound):
		return failNotFound
	}

	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) || errors.Is(err, io.ErrUnexpectedEOF) {
		return failBadPayload
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return failTimeout
	}

	return failUpstream
}
