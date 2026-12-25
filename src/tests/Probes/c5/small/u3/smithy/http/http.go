package http

import "fmt"

type ResponseError struct {
	Code int
	Err  error
}

func (e *ResponseError) Unwrap() error { return e.Err }
func (e *ResponseError) Error() string { return fmt.Sprintf("http %d: %v", e.Code, e.Err) }
