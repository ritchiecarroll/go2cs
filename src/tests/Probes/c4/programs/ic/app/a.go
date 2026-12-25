package app

import "example.com/ic/lib"

type inner struct {
	lib.ResponseWriter
	K int
}

func Make(r lib.ResponseWriter) *inner { return &inner{r, 1} }

type Mutex struct {
	N int
}
