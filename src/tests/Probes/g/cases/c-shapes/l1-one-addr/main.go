package main

import "unsafe"

var sink uint32

func f(x, y float32) {
var ux struct{ A uint32 }
	ux.A = uint32(x)
	sink = *(*uint32)(unsafe.Pointer(&ux))
}

func main() { f(1, 2) }
