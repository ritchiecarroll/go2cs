package main

import (
	"fmt"

	"example.com/probe/lib"
	"example.com/probe/lib2"
)

type l0 struct{ ID int }
type l1 struct{ l0 }
type D l1
type z struct{ l0 }
type z1 struct{ z }
type z2 struct{ z1 }
type X struct {
	D
	z2
}
type XP struct {
	*D
	z2
}

type w1 struct{ lib2.D4 }
type w2 struct{ w1 }
type A struct {
	lib.Top
	w2
}
type B struct {
	lib.Def
	w2
}
type C struct {
	lib.PT
	w2
}
type n0 struct{ V int }
type n1 struct{ n0 }
type n2 struct{ n1 }
type n3 struct{ n2 }
type n4 struct{ n3 }
type F struct {
	lib.Top
	n4
}
type G struct {
	*lib.Def
	n4
}

func main() {
	x := X{}
	x.z2.ID = 100
	x.ID = 1
	p := &x
	p.ID++
	fmt.Println(x.ID, p.ID, x.z2.ID)
	xp := XP{D: &D{}}
	q := &xp
	q.ID = 7
	fmt.Println(xp.ID, q.ID, xp.z2.ID)
	a := A{}
	pa := &a
	pa.ID = 5
	a.ID++
	fmt.Println(a.ID, pa.ID, a.Top.ID, a.w2.ID)
	b := B{}
	pb := &b
	pb.ID = 5
	b.ID++
	fmt.Println(b.ID, pb.ID, b.Def.ID, b.w2.ID)
	c := C{PT: lib.NewPT()}
	pc := &c
	pc.ID++
	c.ID++
	fmt.Println(c.ID, pc.ID, c.PT.ID, c.w2.ID)
	f := F{}
	pf := &f
	pf.V = 3
	f.V++
	fmt.Println(f.V, pf.V, f.Top.V, f.n4.V)
	g := G{Def: &lib.Def{}}
	pg := &g
	pg.V = 3
	g.V++
	r := &pg.V
	*r++
	fmt.Println(g.V, pg.V, g.Def.V, g.n4.V)
}
