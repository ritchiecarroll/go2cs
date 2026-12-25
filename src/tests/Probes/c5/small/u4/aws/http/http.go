package http

import (
	"errors"

	smithyhttp "example.com/u4/smithy/http"
)

type ResponseError struct {
	*smithyhttp.ResponseError
	RequestID string
}

func (e *ResponseError) Error() string { return "id " + e.RequestID + ", " + e.ResponseError.Error() }

func (e *ResponseError) As(target any) bool { return errors.As(e.ResponseError, target) }

func Wrap(code int) error {
	return &ResponseError{ResponseError: &smithyhttp.ResponseError{Code: code, Err: errors.New("bad")}, RequestID: "7"}
}
