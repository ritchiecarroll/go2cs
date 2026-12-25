package main

import (
	"fmt"
	"reflect"

	"q3/lib"
)

type WN struct{ lib.Near }
type WP struct{ lib.NearPtr }

// A: Near's Decode is three down, Far's two and one hidden level: Go takes the shallowest.
type A struct {
	lib.Far
	WN
}

type B struct {
	lib.Far
	WP
}

type C struct {
	*lib.Far
	*WP
}

type G[T any] struct {
	lib.NearPtr
	v T
}

type D struct {
	lib.Far
	G[int]
}

type E A

func leaf(n int) *lib.NearLeaf { return &lib.NearLeaf{N: n} }

func main() {
	a := A{}
	p := &a.N
	*p = 5
	fmt.Println(a.N, p == &a.NearLeaf.N, p == &a.WN.Near.NearLeaf.N, a.Get(), a.Decode(), a.F)
	f := &a.F
	*f = 9
	fmt.Println(a.F, *f)

	old := leaf(1)
	b := B{WP: WP{lib.NearPtr{NearLeaf: old}}}
	q := &b.N
	get := b.Get
	add := b.Decode
	b.NearLeaf = leaf(2)
	*q = 10
	fmt.Println(old.N, b.N, q == &old.N, get(), add(), old.N, b.N, b.Decode(), b.N)

	pb := &b
	q = &pb.N
	old = pb.NearLeaf
	pb.NearLeaf = leaf(3)
	*q = 20
	fmt.Println(old.N, pb.N, lib.Decoder(pb).Decode(), pb.N)

	c := C{&lib.Far{}, &WP{lib.NearPtr{NearLeaf: leaf(4)}}}
	q = &c.N
	old = c.NearLeaf
	c.NearLeaf = leaf(5)
	*q = 30
	fmt.Println(old.N, c.N, lib.Decoder(c).Decode(), lib.Decoder(&c).Decode(), c.N)

	d := D{G: G[int]{NearPtr: lib.NearPtr{NearLeaf: leaf(6)}}}
	q = &d.N
	old = d.NearLeaf
	d.NearLeaf = leaf(7)
	*q = 40
	fmt.Println(old.N, d.N, lib.Decoder(d).Decode(), lib.Decoder(&d).Decode(), d.N)

	e := E{}
	q = &e.N
	*q = 50
	fmt.Println(e.N, lib.Decoder(&e).Decode(), e.N, (*E).Decode(&e), e.N)
	_, ok := any(e).(lib.Decoder)
	fmt.Println(ok, reflect.TypeOf(e).NumMethod(), reflect.TypeOf(&e).NumMethod(), reflect.ValueOf(&e).MethodByName("Decode").Call(nil)[0], e.N)
}
