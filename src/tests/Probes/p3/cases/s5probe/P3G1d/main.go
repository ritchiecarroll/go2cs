package main

import (
	"fmt"

	"P3G1d/lib"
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

type SelfI interface {
	Self() *lib.Box[int]
	IsNil() bool
}

type W1 struct{ *lib.Box[int] }
type W2 struct{ *lib.Pair[string, int] }
type W4 struct{ *lib.Box[lib.Box[int]] }
type W5 struct{ *lib.Box[*int] }
type W8 struct {
	*lib.Box[int]
	*lib.Crate[string]
}

func try(name string, f func()) {
	defer func() { fmt.Println(name, "panicked:", recover() != nil) }()
	f()
}

func main() {
	var z W1
	var zi SelfI = z
	fmt.Println("nil", zi.Self() == nil, zi.IsNil())
	var zs Setter = z
	try("nil get", func() { fmt.Println(zs.Get()) })
	try("nil set", func() { zs.Set(1) })
	var zv Valer = z
	try("nil val", func() { fmt.Println(zv.Val()) })
	var zp SelfI = &z
	fmt.Println("nil ptr", zp.Self() == nil, zp.IsNil())

	w1 := W1{&lib.Box[int]{V: 1}}
	var s Setter = w1
	s.Set(11)
	fmt.Println("w1", s.Get(), w1.Box.V, w1.Get())
	var v Valer = w1
	fmt.Println("w1 val", v.Val())
	var sp Setter = &w1
	sp.Set(12)
	fmt.Println("w1 ptr", sp.Get(), w1.Box.V)

	w2 := W2{&lib.Pair[string, int]{A: "a", B: 2}}
	var f Firster = w2
	fmt.Println("w2", f.First(), f.Swap(22), w2.Pair.B)

	w4 := W4{&lib.Box[lib.Box[int]]{V: lib.Box[int]{V: 4}}}
	var g4 BoxGetter = w4
	fmt.Println("w4", g4.Get().V)

	n := 5
	w5 := W5{&lib.Box[*int]{V: &n}}
	var g5 PtrGetter = w5
	*g5.Get() = 55
	fmt.Println("w5", n, g5.Self() == w5.Box)

	w8 := W8{&lib.Box[int]{V: 8}, &lib.Crate[string]{C: "c"}}
	var b Both = w8
	fmt.Println("w8", b.Get(), b.Open(), b.Open(), w8.Crate.N)
}
