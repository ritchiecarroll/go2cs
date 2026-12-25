// Package http, the second of two with this name: it converts nothing.
package http

type ResponseError struct{ Code int }

func (e *ResponseError) Error() string { return "y/http response error" }
