package main

import (
	"fmt"
	"unsafe"
)

type point struct{ x, y int64 }

func (p point) String() string { return fmt.Sprint(p.x, "/", p.y) }

// A type named _ is checked when the package compiles and cannot be used after that. These two hold the size of point
// at 16 bytes.
type _ [16 - unsafe.Sizeof(point{})]byte
type _ [unsafe.Sizeof(point{}) - 16]byte

type (
	_ point // a comment beside it
	_ struct {
		point
		n int // a comment inside it
	}
	// A doc comment above it.
	_ int
	_ = point
	_ interface{ String() string }
	_ func(point) string
	_ map[string]*point
)

// Each generic one is checked too.
type _[T any] struct{ item T }

func local() string {
	type _ int
	type _ struct{ n int }

	type pair struct{ a, b point }

	return fmt.Sprint(pair{point{1, 2}, point{3, 4}})
}

func main() {
	_ = point{5, 6}
	fmt.Println(point{7, 8}, local())
}
