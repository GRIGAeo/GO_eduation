package movie

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
)

const (
	FailNotFound   = "not_found"
	FailTimeout    = "timeout"
	FailUpstream   = "upstream"
	FailBadPayload = "bad_payload"
)

func failCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.Canceled):
		return ""
	case errors.Is(err, context.DeadlineExceeded):
		return FailTimeout
	case errors.Is(err, ErrNotFound):
		return FailNotFound
	}

	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) || errors.Is(err, io.ErrUnexpectedEOF) {
		return FailBadPayload
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return FailTimeout
	}

	return FailUpstream
}
