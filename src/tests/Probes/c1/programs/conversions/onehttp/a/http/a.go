package http

type ResponseError struct{ Code int }

func (e *ResponseError) Error() string { return "a" }
