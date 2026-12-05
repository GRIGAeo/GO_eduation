package grpcapi

import (
	moviev1 "GO_education/api/gen/movie/v1"
	"GO_education/internal/movie"
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	svc *movie.Service
	moviev1.UnimplementedMoviesServiceServer
}

func NewServer(svc *movie.Service) *Server {
	return &Server{
		svc: svc,
	}
}

var _ moviev1.MoviesServiceServer = (*Server)(nil)

func (s *Server) LoadMovies(ctx context.Context, req *moviev1.LoadMoviesRequest) (*moviev1.LoadMoviesResponse, error) {
	from := req.GetFrom()
	to := req.GetTo()
	code := movie.ValidateRange(int(from), int(to))
	if code != movie.AllGood {
		return nil, toStatus(code)
	}

	maxTime := movie.CalculateMaxTime(int(from), int(to))
	ctx, cancel := context.WithTimeout(ctx, maxTime)
	defer cancel()

	movies, fails := s.svc.LoadRange(ctx, int(from), int(to))

	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return nil, status.Error(codes.Canceled, "")
	case errors.Is(ctx.Err(), context.DeadlineExceeded) && (len(movies)+len(fails)) > 0:
		return &moviev1.LoadMoviesResponse{Movies: moviesToProto(movies), Fails: failsToProto(fails)}, nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, status.Error(codes.DeadlineExceeded, "the total request time to the stand exceeded the limit")
	}

	return &moviev1.LoadMoviesResponse{Movies: moviesToProto(movies), Fails: failsToProto(fails)}, nil
}

func (s *Server) GetLastMovie(ctx context.Context, _ *moviev1.GetLastMovieRequest) (*moviev1.Movie, error) {
	ctx, cancel := context.WithTimeout(ctx, movie.LastIDMaxTime)
	defer cancel()
	lastMovie, err := s.svc.LastID(ctx)
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return nil, status.Error(codes.Canceled, "")
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, status.Error(codes.DeadlineExceeded, "the total request time to the stand exceeded 60 seconds")
	case errors.Is(err, movie.ErrNotFound):
		return nil, status.Error(codes.NotFound, "there are no movies on the server")
	case err != nil:
		return nil, status.Error(codes.Unavailable, "failed to query the movie stand")
	}
	return movieToProto(lastMovie), nil
}
