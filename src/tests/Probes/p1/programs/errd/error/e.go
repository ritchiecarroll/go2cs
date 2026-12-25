package uerr

import "errors"

type Error interface {
	error
	Code() int
}

type client struct{ err error }

func (c client) Error() string { return "client: " + c.err.Error() }
func (c client) Code() int     { return 7 }

func New(s string) Error { return client{errors.New(s)} }
