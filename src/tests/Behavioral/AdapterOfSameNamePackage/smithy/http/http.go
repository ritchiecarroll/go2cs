// Package http has the name of aws/http and types of the same names. It converts none of them to an interface itself.
package http

import "fmt"

type ResponseError struct {
	Status int
	Err    error
}

func (e *ResponseError) Error() string   { return fmt.Sprintf("http %d: %v", e.Status, e.Err) }
func (e *ResponseError) Unwrap() error   { return e.Err }
func (e *ResponseError) StatusCode() int { return e.Status }

type Code struct{ N int }

func (c Code) Error() string { return fmt.Sprint("smithy code ", c.N) }
