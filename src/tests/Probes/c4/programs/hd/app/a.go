package app

import (
	"errors"
	errors0 "example.com/hd/errors"
)

type Mutex struct {
	errors0.ResponseWriter
	N int
}

var E = errors.New("x")
