// Package http, the first of two with this name: it converts its own type to error.
package http

type ResponseError struct{ Code int }

func (e *ResponseError) Error() string { return "x/http response error" }

func New(code int) error { return &ResponseError{code} }
