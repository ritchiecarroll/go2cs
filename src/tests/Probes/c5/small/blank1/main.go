package main

import (
	"fmt"
	"unsafe"
)

type T struct{ a, b int64 }

func (t T) M() int { return 1 }

// The size of T is checked when this compiles.
type _ [16 - unsafe.Sizeof(T{})]byte
type _ [unsafe.Sizeof(T{}) - 16]byte

func main() { fmt.Println(T{1, 2}) }
