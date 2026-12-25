package http

import ahttp "example.com/twohttp/a/http"

type ResponseError struct{ *ahttp.ResponseError }

func (e *ResponseError) Error() string { return "b " + e.ResponseError.Error() }

func New() error { return &ResponseError{&ahttp.ResponseError{Code: 1}} }
