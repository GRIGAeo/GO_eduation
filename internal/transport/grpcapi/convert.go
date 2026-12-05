package grpcapi

import (
	moviev1 "GO_education/api/gen/movie/v1"
	"GO_education/internal/movie"
)

func movieToProto(m movie.Movie) *moviev1.Movie {
	return &moviev1.Movie{
		Id:       int32(m.ID),
		Year:     int32(m.Year),
		Title:    m.Title,
		Director: m.Director,
	}
}

func moviesToProto(movies []movie.Movie) []*moviev1.Movie {
	res := make([]*moviev1.Movie, 0, len(movies))
	for _, m := range movies {
		res = append(res, movieToProto(m))
	}
	return res
}

func failToProto(f movie.Fail) *moviev1.Fail {
	return &moviev1.Fail{
		Id:   int32(f.ID),
		Code: f.Code,
	}
}

func failsToProto(fails []movie.Fail) []*moviev1.Fail {
	res := make([]*moviev1.Fail, 0, len(fails))
	for _, f := range fails {
		res = append(res, failToProto(f))
	}
	return res
}
