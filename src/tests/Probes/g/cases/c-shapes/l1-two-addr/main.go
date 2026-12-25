package main

import "unsafe"

var sink uint32

func f(x, y float32) {
var ux, uy struct{ A uint32 }
	ux.A, uy.A = uint32(x), uint32(y)
	sink = *(*uint32)(unsafe.Pointer(&ux)) + *(*uint32)(unsafe.Pointer(&uy))
}

func main() { f(1, 2) }
