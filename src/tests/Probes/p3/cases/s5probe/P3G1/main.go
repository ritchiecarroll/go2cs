package main

import (
	"fmt"

	"P3G1/lib"
)

type Setter interface {
	Set(int)
	Get() int
}
type Valer interface{ Val() int }
type Firster interface {
	First() string
	Swap(int) int
}
type Both interface {
	Get() int
	Open() string
}
type BoxGetter interface{ Get() lib.Box[int] }
type PtrGetter interface {
	Get() *int
	Self() *lib.Box[*int]
}

type W1 struct{ *lib.Box[int] }
type W2 struct{ *lib.Pair[string, int] }
type W3 struct{ lib.Box[int] }
type W4 struct{ *lib.Box[lib.Box[int]] }
type W5 struct{ *lib.Box[*int] }
type W6[T any] struct{ *lib.Box[T] }
type W8 struct {
	*lib.Box[int]
	*lib.Crate[string]
}
type Mid struct{ *lib.Box[int] }
type Outer struct{ *Mid }

func main() {
	w1 := W1{&lib.Box[int]{V: 1}}
	var s Setter = w1
	s.Set(11)
	fmt.Println("w1", s.Get(), w1.V, w1.Get())
	var v Valer = w1
	fmt.Println("w1 val", v.Val())
	var sp Setter = &w1
	sp.Set(12)
	fmt.Println("w1 ptr", sp.Get(), w1.V)

	w2 := W2{&lib.Pair[string, int]{A: "a", B: 2}}
	var f Firster = w2
	fmt.Println("w2", f.First(), f.Swap(22), w2.B)

	w3 := &W3{lib.Box[int]{V: 3}}
	var s3 Setter = w3
	s3.Set(33)
	fmt.Println("w3", s3.Get(), w3.V)
	var v3 Valer = *w3
	fmt.Println("w3 val", v3.Val())

	w4 := W4{&lib.Box[lib.Box[int]]{V: lib.Box[int]{V: 4}}}
	var g4 BoxGetter = w4
	fmt.Println("w4", g4.Get().V)

	n := 5
	w5 := W5{&lib.Box[*int]{V: &n}}
	var g5 PtrGetter = w5
	*g5.Get() = 55
	fmt.Println("w5", n, g5.Self() == w5.Box)

	w6 := W6[int]{&lib.Box[int]{V: 6}}
	var s6 Setter = w6
	s6.Set(66)
	fmt.Println("w6", s6.Get(), w6.V)

	w8 := W8{&lib.Box[int]{V: 8}, &lib.Crate[string]{C: "c"}}
	var b Both = w8
	fmt.Println("w8", b.Get(), b.Open(), b.Open(), w8.N)

	o := Outer{&Mid{&lib.Box[int]{V: 9}}}
	var so Setter = o
	so.Set(99)
	fmt.Println("outer", so.Get(), o.V)
}
