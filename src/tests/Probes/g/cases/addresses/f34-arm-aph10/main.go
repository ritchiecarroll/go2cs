// FOUND 3, item 4 and FOUND 4 probe.
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Inner struct{ f S }

type E struct {
	f  S
	ea [2]Inner
}

type Emb struct{ S }

type EI struct{ in Emb }

type Outer struct{ *E }

type OuterI struct{ *EI }

// FOUND 3: a generic owner of the embedded pointer.
type GE[T any] struct{ v T }

type GO[T any] struct{ *GE[T] }

func generic[T any](o GO[T], set func(*T)) { p := &o.v; set(p) }

// FOUND 4: an array field promoted through the embedded pointer, on a value receiver.
func (r Outer) elemAddr() { p := &r.ea[1].f; p.Inc() }

// Item 4: a deferred promoted method whose receiver is behind the hop.
func deferHop(mo map[string]*OuterI) { defer mo["a"].in.Inc() }

func main() {
	o := GO[int]{&GE[int]{v: 1}}
	generic(o, func(p *int) { *p += 6 })
	fmt.Println("generic", o.v)
	r := Outer{&E{}}
	r.elemAddr()
	fmt.Println("elem addr", r.ea[1].f.n)
	mo := map[string]*OuterI{"a": {&EI{}}}
	deferHop(mo)
	fmt.Println("defer hop", mo["a"].in.n)
}
