package movie

import (
	"context"
	"errors"
	"sync"
)

const workers = 8

type result struct {
	mov Movie
	id  int
	err error
}

type Source interface {
	FetchMovie(ctx context.Context, id int) (Movie, error)
}

type Service struct {
	src Source
}

func NewService(src Source) *Service { return &Service{src: src} }

func (s *Service) LoadRange(ctx context.Context, from, to int) ([]Movie, []Fail) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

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

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				m, err := s.src.FetchMovie(ctx, id)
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
	failed := make([]Fail, 0)
	for r := range results {
		switch {
		case r.err == nil:
			movies = append(movies, Movie{ID: r.id, Title: r.mov.Title, Year: r.mov.Year, Director: r.mov.Director})
		case errors.Is(r.err, ErrNotFound):
			failed = append(failed, Fail{ID: r.id, Code: FailNotFound})
			stopOnce.Do(func() {
				close(stop)
			})
		case r.err != nil:
			if code := failCode(r.err); code != "" {
				failed = append(failed, Fail{ID: r.id, Code: code})
			}
		}
	}
	return movies, failed
}

func (s *Service) LastID(ctx context.Context) (Movie, error) {
	lowerBound := 1
	upperBound, err := searchUpperBounds(ctx, lowerBound, s)
	if err != nil {
		return Movie{}, err
	}
	lowerBound = upperBound / 2

	return binarySearchLastID(ctx, lowerBound, upperBound, s)
}

func searchUpperBounds(ctx context.Context, upperBound int, s *Service) (int, error) {
	_, err := s.src.FetchMovie(ctx, upperBound)
	if upperBound == 1 && err != nil {
		return 0, err
	}
	if err != nil && !errors.Is(err, ErrNotFound) {
		return 0, err
	}
	if err == nil {
		return searchUpperBounds(ctx, upperBound*2, s)
	}
	return upperBound, nil
}

func binarySearchLastID(ctx context.Context, lowerBound, upperBound int, s *Service) (Movie, error) {
	if upperBound-lowerBound == 1 {
		return s.src.FetchMovie(ctx, lowerBound)
	}
	middle := lowerBound + (upperBound-lowerBound)/2
	_, err := s.src.FetchMovie(ctx, middle)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Movie{}, err
	}
	if err == nil {
		return binarySearchLastID(ctx, middle, upperBound, s)
	}
	return binarySearchLastID(ctx, lowerBound, middle, s)
}
