package lib

import "unsafe"

type T struct {
	N int32
	A [4]byte
}

func From(p unsafe.Pointer) *T { return (*T)(p) }
