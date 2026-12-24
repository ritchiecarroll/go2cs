// Package http converts its own ResponseError and Code to error, and its ResponseError to its own Coder, so its
// assembly publishes adapters for them.
package http

import (
	"errors"
	"fmt"

	smithyhttp "AdapterOfSameNamePackage/smithy/http"
)

type Coder interface{ StatusCode() int }

type ResponseError struct {
	*smithyhttp.ResponseError
	RequestID string
}

func (e *ResponseError) Error() string {
	return "request " + e.RequestID + ", " + e.ResponseError.Error()
}

func (e *ResponseError) As(target any) bool { return errors.As(e.ResponseError, target) }

type Code struct{ N int }

func (c Code) Error() string { return fmt.Sprint("aws code ", c.N) }

func Wrap(status int) error {
	return &ResponseError{&smithyhttp.ResponseError{Status: status, Err: errors.New("bad")}, "7"}
}

func AsCoder(e *ResponseError) Coder { return e }

func Fail(n int) error { return Code{n} }
