package app

import "example.com/hc/errors"

type Mutex struct {
	errors.ResponseWriter
	N int
}
