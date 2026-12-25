package main

import (
	"errors"
	"fmt"
	"u12addr/lib"
)

func main() {
	e := &lib.ErrMissing
	*e = errors.New("changed")
	fmt.Println(lib.Err())
	n := &lib.N
	*n = 7
	fmt.Println(lib.Nv())
	i := 1
	p := &lib.P
	*p = &i
	fmt.Println(lib.PNil())
	lib.ErrMissing = errors.New("assigned")
	fmt.Println(lib.Err())
}
