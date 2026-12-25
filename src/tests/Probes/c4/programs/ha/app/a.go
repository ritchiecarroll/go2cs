package app

import errors0 "example.com/ha/errors"

type Mutex struct {
	errors0.ResponseWriter
	N int
}
