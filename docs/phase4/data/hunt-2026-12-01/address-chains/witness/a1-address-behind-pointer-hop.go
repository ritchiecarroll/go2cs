// Witness A1: an address (or pointer-method call) whose path crosses a pointer hop and then goes deeper. The C#
// boxes a copy of the value behind the hop (`Ꮡ(r.e).Ꮡf`, `Ꮡ(r[0].f.f)...`, `Ꮡ((r.p.ValueSlot)[1].f).Ꮡf`), so the
// write lands in the copy. Go prints:
//   embedptr 6
//   map 2
//   slice 6
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

// through an embedded pointer: r.e.f is r.(*E).e.f
type Inner struct{ f S }
type E struct{ e Inner }
type Outer struct{ *E }

// through a map whose values are pointers
type M2 struct{ f S }
type M1 struct{ f M2 }

// through a pointer to a slice
type L2 struct{ f S }
type L1 struct{ f L2 }
type LS []L1
type LP struct{ p *LS }

func main() {
	r := Outer{&E{e: Inner{f: S{n: 1}}}}
	p := &r.e.f
	p.n += 5
	fmt.Println("embedptr", r.e.f.n)

	m := map[int]*M1{0: {f: M2{f: S{n: 1}}}}
	m[0].f.f.Inc()
	fmt.Println("map", m[0].f.f.n)

	ls := LS{{f: L2{f: S{n: 1}}}, {f: L2{f: S{n: 1}}}}
	lp := LP{p: &ls}
	q := &(*lp.p)[1].f.f
	q.n += 5
	fmt.Println("slice", (*lp.p)[1].f.f.n)
}
