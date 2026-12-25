package app

import errors0 "example.com/hb/lib"

type Mutex struct {
	errors0.ResponseWriter
	N int
}
