package main

import "fmt"

// A pointer method promoted from an embedded struct, called on a generic struct instance reached through a pointer
// field or held in a package variable: the call takes the embed's address inside the instance's storage.

type Base struct{ k int }

func (b *Base) Bump()   { b.k += 10 }
func (b Base) Val() int { return b.k }

type G[T any] struct {
	Base
	n int
	t T
}

func (g *G[T]) Own() { g.n++ }

type Inner struct{ f G[int] }
type R struct{ p *Inner }
type RV struct{ f G[int] }

var pkgG G[int]

func main() {
	// G's witness: through a pointer field.
	r := R{p: &Inner{f: G[int]{n: 1}}}
	r.p.f.Bump()
	fmt.Println("ptrfield", r.p.f.k)

	// A package variable.
	pkgG.Bump()
	fmt.Println("pkgvar", pkgG.k)

	// Near misses: a local, a value field, a slice element, the instance's own method, a value method, an address.
	var g G[int]
	g.Bump()
	fmt.Println("ident", g.k)

	rv := RV{}
	rv.f.Bump()
	fmt.Println("valuefield", rv.f.k)

	s := []G[int]{{}}
	s[0].Bump()
	fmt.Println("slice", s[0].k)

	r.p.f.Own()
	fmt.Println("own", r.p.f.n, r.p.f.Val())

	pf := &r.p.f.n
	*pf += 5
	fmt.Println("addr", r.p.f.n)
}
