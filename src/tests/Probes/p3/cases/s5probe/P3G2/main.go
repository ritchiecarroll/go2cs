package main

import (
	"fmt"

	"P3G2/lib"
)

type PP interface{ Get() **int }
type SecondP interface{ Second() *int }
type FirstP interface{ First() *int }
type SliceP interface{ Get() []*int }
type MapP interface{ Get() map[string]*int }
type FuncP interface{ Get() func(*int) int }
type ChanP interface{ Get() chan *int }
type BoxP interface{ Get() *lib.Box[*int] }

type V1 struct{ lib.Box[*int] }
type V2 struct{ lib.Pair[*int, string] }
type V3 struct{ lib.Pair[string, *int] }
type V4 struct{ *lib.Box[**int] }
type V5 struct{ *lib.Box[[]*int] }
type V6 struct{ lib.Box[map[string]*int] }
type V7 struct{ lib.Box[func(*int) int] }
type V8 struct{ lib.Box[chan *int] }
type V10[T any] struct{ *lib.Box[*T] }
type V11 struct{ *lib.Box[*lib.Box[*int]] }

func main() {
	n := 1
	p := &n

	v1 := &V1{lib.Box[*int]{V: p}}
	var g1 lib.PGetter = v1
	*g1.Get() = 10
	fmt.Println("v1", n, *v1.V, lib.Use(v1))

	v2 := &V2{lib.Pair[*int, string]{A: p, B: "b"}}
	var f2 FirstP = v2
	*f2.First() = 20
	fmt.Println("v2", n, v2.B)

	v3 := &V3{lib.Pair[string, *int]{A: "a", B: p}}
	var s3 SecondP = v3
	*s3.Second() = 30
	fmt.Println("v3", n, v3.A)

	v4 := V4{&lib.Box[**int]{V: &p}}
	var g4 PP = v4
	**g4.Get() = 40
	fmt.Println("v4", n, *v4.V == p)

	v5 := V5{&lib.Box[[]*int]{V: []*int{p}}}
	var g5 SliceP = v5
	*g5.Get()[0] = 50
	fmt.Println("v5", n, len(v5.V))

	v6 := &V6{lib.Box[map[string]*int]{V: map[string]*int{"k": p}}}
	var g6 MapP = v6
	*g6.Get()["k"] = 60
	fmt.Println("v6", n, len(v6.V))

	v7 := &V7{lib.Box[func(*int) int]{V: func(q *int) int { return *q + 1 }}}
	var g7 FuncP = v7
	fmt.Println("v7", g7.Get()(p), v7.V(p))

	c := make(chan *int, 1)
	v8 := &V8{lib.Box[chan *int]{V: c}}
	var g8 ChanP = v8
	g8.Get() <- p
	fmt.Println("v8", *<-v8.V)

	v10 := V10[int]{&lib.Box[*int]{V: p}}
	var g10 lib.PGetter = v10
	*g10.Get() = 100
	fmt.Println("v10", n, lib.Use(v10))

	v11 := V11{&lib.Box[*lib.Box[*int]]{V: &lib.Box[*int]{V: p}}}
	var g11 BoxP = v11
	*g11.Get().Get() = 110
	fmt.Println("v11", n, v11.V.V == p)

	h1 := &lib.H1{Box: lib.Box[*int]{V: p}}
	var gh lib.PGetter = h1
	*gh.Get() = 120
	fmt.Println("h1", n, lib.Use(h1))

	h2 := lib.H2{Pair: &lib.Pair[string, *int]{A: "x", B: p}}
	var sh SecondP = h2
	*sh.Second() = 130
	fmt.Println("h2", n, h2.First())

	h3 := lib.H3{Box: &lib.Box[**int]{V: &p}}
	var ph PP = h3
	**ph.Get() = 140
	fmt.Println("h3", n, *h3.Self().V == p)
}
