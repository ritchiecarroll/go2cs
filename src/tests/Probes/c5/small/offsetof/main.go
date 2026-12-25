package main

import "fmt"
import "unsafe"

type E struct{ A, B int64 }
type S[K any] struct {
	A K
	E
}

func off[K any]() uintptr { var d S[K]; return unsafe.Offsetof(d.B) }
func main()               { fmt.Println(off[int64]()) }
