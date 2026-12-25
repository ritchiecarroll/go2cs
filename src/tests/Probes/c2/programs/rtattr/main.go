package main

import (
	"fmt"

	"example/rtattr/a"
	"example/rtattr/b"
)

// At has the name of the two structs it converts between.
type At struct {
	a.At
	Data []byte
}

func conv(x *a.At) b.At { return b.At(*x) }

func main() {
	v := At{a.At{Len: 1, Type: 2}, nil}
	w := conv(&v.At)
	w.Len++
	fmt.Println(w, v, a.At(w))
}
