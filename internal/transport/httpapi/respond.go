package httpapi

import (
	"GO_education/internal/movie"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResp struct {
	Error ErrorDetail `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResp{
		Error: ErrorDetail{Code: code, Message: message},
	})
}

func writeMovies(w http.ResponseWriter, movies []movie.Movie, fails []movie.Fail) {
	w.Header().Set("Content-Type", "application/json")
	if len(fails) > 0 {
		sort.Slice(fails, func(i, j int) bool { return fails[i].ID < fails[j].ID })
		parts := make([]string, 0, len(fails))
		firstNotFound := 0

		for _, f := range fails {
			if f.Code == movie.FailNotFound {
				if firstNotFound == 0 {
					firstNotFound = f.ID
				}
				continue
			}
			parts = append(parts, fmt.Sprintf("%d:%s", f.ID, f.Code))
		}

		if firstNotFound != 0 {
			w.Header().Set("X-First-Not-Found-ID", strconv.Itoa(firstNotFound))
		}
		if len(parts) > 0 {
			w.Header().Set("X-Partial-Errors", strings.Join(parts, ","))
			w.WriteHeader(http.StatusPartialContent)
		}
	}

	if movies == nil {
		movies = []movie.Movie{}
	}

	json.NewEncoder(w).Encode(movies)
}
