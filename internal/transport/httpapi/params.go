package httpapi

import (
	"GO_education/internal/movie"
	"fmt"
	"net/http"
	"strconv"
)

const (
	failInvalidForm     = "invalid_form"
	failInvalidArgument = "invalid_argument"
	allGood             = movie.AllGood
	maxRange            = movie.MaxRange
)

type rangeParams struct {
	from int
	to   int
}

func parseRange(r *http.Request) (rangeParams, string, string) {
	if err := r.ParseForm(); err != nil {
		return rangeParams{}, failInvalidForm, "Failed to parse request parameters. Check the data format"
	}
	from, err := strconv.Atoi(r.Form.Get("from"))
	if err != nil {
		return rangeParams{}, failInvalidArgument, "The \"from\" argument must be a natural number"
	}

	to, err := strconv.Atoi(r.Form.Get("to"))
	if err != nil {
		return rangeParams{}, failInvalidArgument, "The \"to\" argument must be a natural number"
	}

	code := movie.ValidateRange(from, to)
	switch {
	case code == movie.FailFromIsLessThanOne:
		return rangeParams{}, failInvalidArgument, "The \"from\" argument must be a natural number"
	case code == movie.FailFromIsGreaterThanTo:
		return rangeParams{}, failInvalidArgument, "The value of the \"from\" argument cannot be greater than the value of the \"to\" argument"
	case code == movie.FailRangeTooLarge:
		return rangeParams{}, failInvalidArgument, fmt.Sprintf("the range must not exceed %d movies", maxRange)
	}

	return rangeParams{from: from, to: to}, allGood, ""
}
