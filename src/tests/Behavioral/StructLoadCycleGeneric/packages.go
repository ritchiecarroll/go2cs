// The generic type and the structs of another package, embedded, defined over and promoted.
package main

import (
	"fmt"

	"StructLoadCycleGeneric/lib"
)

type PA struct {
	b PB
	v int
}
type PB struct{ kids lib.Wrap[PA] }

type Mine lib.PubIn
type Emb struct {
	lib.PubIn
	X int
}
type PD PB

func packages() {
	a := PA{v: 1}
	a.b.kids.Add(PA{v: 2})
	fmt.Println(a.b.kids.N(), a.b.kids.Items[0].v)
	p := lib.Pub{ID: 1}
	p.In.Kids.Add(lib.Pub{ID: 2})
	p.In.Kids.Items[0].ID = 5
	p.In.Small().Add(p)
	q := &p.In.Kids
	q.Items = append(q.Items, p)
	fmt.Println(p.In.Kids.N(), len(p.In.Kids.Items), p.In.Small().N(), p.In.Kids.Items[0].ID)
	m := Mine(p.In)
	m.Kids.Items = nil
	m.Kids.Add(p)
	fmt.Println(len(m.Kids.Items), len(p.In.Kids.Items), m.Kids.N())
	e := Emb{PubIn: p.In}
	e.Kids.Add(p)
	ep := &e
	ep.Kids.Add(p)
	ep.PubIn.Kids.Items[1].ID = 8
	fmt.Println(len(e.Kids.Items), e.PubIn.Kids.N(), ep.Kids.Items[1].ID)
	var h lib.Holder
	h.Kids.Add(p)
	(&h).Small().Add(p)
	fmt.Println(h.Kids.N(), h.Small().N())
	d := PD(a.b)
	d.kids.Add(a)
	fmt.Println(d.kids.N(), a.b.kids.N())
	f := func() lib.PubIn { return p.In }
	fmt.Println(f().Kids.Items[0].ID, f().Kids.N(), lib.PubIn{}.Kids.N())
	fmt.Printf("%v %T\n", lib.Pub{ID: 3}, e.Kids)
	var le ListEmb
	le.Lists = append(le.Lists, lib.List{ID: 1})
	lp := &le.Lists
	*lp = append(*lp, lib.List{ID: 2})
	(&le).Lists[0].ID = 3
	fmt.Println(len(le.Lists), le.ListIn.Lists[0].ID, len((*lp)))
}

// ListEmb promotes a field that is stored as golib's cell in another package.
type ListEmb struct {
	lib.ListIn
	X int
}
