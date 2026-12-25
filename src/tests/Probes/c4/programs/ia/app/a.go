package app

import "example.com/ia/lib"

type inner struct {
	lib.ResponseWriter
	K int
}
type Mutex struct {
	*inner
	N int
}
