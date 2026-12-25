package main

import "fmt"

type Base struct{ k int }

func (b *Base) Bump() { b.k += 10 }

type S struct {
	Base
	n int
}

type G[T any] struct {
	Base
	n int
}

type MG struct{ f G[int] }

type In struct{ f S }
type Ee struct{ e In }
type El struct{ *Ee }

type Ar [2]struct{ f S }
type Em struct{ e Ar }
type ME struct{ Em }

type Rv struct{ *Ee }

func (r *Rv) promoted() { r.e.f.Bump() }

func main() {
	m := map[int]*MG{0: {f: G[int]{n: 1}}}
	m[0].f.Bump()
	a := [2]El{{&Ee{}}, {&Ee{}}}
	p := &a[1].e.f
	p.n += 5
	me := map[int]*ME{0: {}}
	me[0].e[1].f.Bump()
	rv := &Rv{&Ee{}}
	rv.promoted()
	fmt.Println(m[0].f.k, a[1].e.f.n, me[0].e[1].f.k, rv.e.f.k)
}
