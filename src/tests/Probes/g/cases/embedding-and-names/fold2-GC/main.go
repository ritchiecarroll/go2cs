package main

import (
	"fmt"

	"GC/lib"
)

// Controls: no defined types anywhere.

type X struct{}

func (X) Decode() string { return "X.Decode" }

type Y struct{}

func (Y) Decode() string { return "Y.Decode" }

type M struct{ X }
type M2 struct{ M }

// Y is one level down, X two, through a pointer embed.
type P1 struct {
	Y
	*M
}

// lib.Direct declares Decode one level down; X is two down, through a pointer embed.
type P2 struct {
	lib.Direct
	*M
}

// The same with a value embed.
type P3 struct {
	lib.Direct
	M
}

// lib.Wrap promotes Decode from two levels down; X is three down.
type P4 struct {
	lib.Wrap
	M2
}

// Two levels each: Go promotes nothing.
type P5 struct {
	lib.Wrap
	M
}

// A field of the name at depth 0 hides the method.
type P6 struct {
	X
	Decode int
}

// Pointer on the shallow side.
type P7 struct {
	*Y
	M
}

func has(v any) string {
	if d, ok := v.(lib.Decoder); ok {
		return d.Decode()
	}
	return "none"
}

func main() {
	p1 := P1{Y{}, &M{}}
	p2 := P2{lib.Direct{}, &M{}}
	p3 := P3{}
	p4 := P4{}
	p7 := P7{&Y{}, M{}}
	fmt.Println("P1", has(p1), has(&p1), p1.Decode())
	fmt.Println("P2", has(p2), has(&p2), p2.Decode())
	fmt.Println("P3", has(p3), has(&p3), p3.Decode())
	fmt.Println("P4", has(p4), has(&p4), p4.Decode())
	fmt.Println("P5", has(P5{}), has(&P5{}))
	fmt.Println("P6", has(P6{}), has(&P6{}), P6{Decode: 3}.Decode)
	fmt.Println("P7", has(p7), has(&p7), p7.Decode())
	var d lib.Decoder = p1
	fmt.Println(d.Decode())
	d = p2
	fmt.Println(d.Decode())
	d = &p2
	fmt.Println(d.Decode())
	d = p4
	fmt.Println(d.Decode())
}
