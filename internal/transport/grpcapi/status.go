package grpcapi

import (
	"GO_education/internal/movie"
	"fmt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toStatus(code string) error {
	switch {
	case code == movie.FailFromIsLessThanOne:
		return status.Error(codes.InvalidArgument, "The \"from\" argument must be a natural number")
	case code == movie.FailFromIsGreaterThanTo:
		return status.Error(codes.InvalidArgument, "The value of the \"from\" argument cannot be greater than the value of the \"to\" argument")
	case code == movie.FailRangeTooLarge:
		return status.Error(codes.InvalidArgument, fmt.Sprintf("the range must not exceed %d movies", movie.MaxRange))
	}

	return status.Error(codes.Unknown, "Unknown error")
}
