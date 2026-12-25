package main

import (
	"fmt"

	"P3PO/lib"
)

type low struct{ id int }
type mid struct{ low }
type b struct {
	mid
	lib.Def
}

// a type of main over lib's struct: its id is lib's, main cannot say it.
type mine lib.Base
type c struct {
	mid
	mine
}

// one embed down beside lib's unexported id: main's.
type h struct {
	low
	lib.Def
}

// exported names behind an unexported embed of lib are main's to say.
type e struct{ lib.Pub }
type f struct{ lib.PubDef }
type g struct{ lib.PP }

type n struct{ n string }
type k struct {
	n
	lib.Pub
}

func main() {
	v := b{mid{low{8}}, lib.NewDef()}
	fmt.Println(1, v.id, v.Name)
	v.id = 80
	fmt.Println(2, v.mid.low.id, lib.ID(v.Def))
	pv := &v
	pv.id++
	pv.Name += "!"
	fmt.Println(3, pv.id, v.mid.low.id, lib.ID(v.Def), pv.Name)

	w := c{mid{low{5}}, mine(lib.NewBase())}
	w.id += 10
	w.Name += "?"
	fmt.Println(4, w.id, w.mid.low.id, lib.BaseID(lib.Base(w.mine)), w.Name)

	x := h{low{1}, lib.NewDef()}
	x.id = 7
	px := &x
	px.id++
	fmt.Println(5, x.id, x.low.id, lib.ID(x.Def), px.Name)

	y := e{lib.NewPub("e")}
	y.Tag += "+"
	y.Extra++
	fmt.Println(6, y.Tag, y.Extra, lib.N(y.Pub))
	z := f{lib.PubDef(lib.NewPub("f"))}
	z.Tag += "+"
	pz := &z
	pz.Extra += 4
	fmt.Println(7, z.Tag, pz.Tag, z.Extra)
	q := g{lib.NewPP("g")}
	q.Tag += "+"
	fmt.Println(8, q.Tag, q.PP.Tag)

	r := k{n{"mine"}, lib.NewPub("k")}
	r.n.n += "!"
	fmt.Println(9, r.n.n, r.Tag, lib.N(r.Pub))
}
