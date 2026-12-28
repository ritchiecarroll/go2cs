// A constraint with a method, for which its interface stands in, and comparable: the struct is a map key.
package main

import (
	"fmt"
)

type Namer interface{ Name() string }
type Con[T Namer] struct {
	xs []T
	ys map[string]T
}

func (c *Con[T]) Add(t T) { c.xs = append(c.xs, t) }
func (c Con[T]) Names() (s string) {
	for _, x := range c.xs {
		s += x.Name() + ";"
	}
	return
}

type Plain[T Namer] struct{ xs []T }
type Cmp[T comparable] struct{ set map[T]bool }

type CA struct {
	b CB
	n string
}
type CB struct {
	kids  Con[CA]
	plain Plain[CA]
}

func (a CA) Name() string { return a.n }

type CK struct {
	i int
	p *KB
	q KC
}
type KB struct{ c Cmp[CK] }
type KC struct{ c Ptrs[CK] }
type Ptrs[T comparable] struct {
	p *T
	c chan T
	i any
}

func constraints() {
	a := CA{n: "root"}
	a.b.kids.Add(CA{n: "x"})
	a.b.kids.Add(CA{n: "y"})
	c := a
	c.b.kids.Add(CA{n: "z"})
	c.b.plain.xs = []CA{a}
	fmt.Println(a.b.kids.Names(), c.b.kids.Names(), c.b.plain.xs[0].Name(), len(c.b.kids.ys))
	k := CK{i: 1}
	k.q.c.p = &CK{i: 2}
	l := k
	m := map[CK]int{k: 1}
	m[l]++
	fmt.Println(k == l, m[k], len(m), k.q == l.q)
	l.q.c.i = 5
	m[l]++
	fmt.Println(k == l, len(m), k.q.c == l.q.c)
}
