package app

import "example.com/ib/lib"

type inner struct {
	lib.ResponseWriter
	Area int
}
type Mutex struct {
	*inner
	N int
}
