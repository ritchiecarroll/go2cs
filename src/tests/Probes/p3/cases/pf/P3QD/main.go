package main

import (
	"fmt"

	"P3QD/lib"
)

type d struct {
	Kind string
	N    int
}

type c struct{ d }

type b struct{ tag string }

func (x b) Kind() string { return "b:" + x.tag }

type a struct {
	b
	c
}

type top struct {
	a
	Z int
}

type ad a

type tp struct {
	*a
	Z int
}

type ltop struct {
	lib.A
	Z int
}

type lad lib.A

type ltp struct {
	*lib.A
	Z int
}

func main() {
	v := a{b{"t"}, c{d{"f", 1}}}
	pv := &v
	pv.N++
	pv.c.d.Kind += "+"
	f := pv.Kind
	fmt.Println(1, v.Kind(), pv.Kind(), f(), v.N, v.c.Kind, pv.c.d.Kind)
	t := top{v, 2}
	pt := &t
	pt.N += 10
	g := t.Kind
	fmt.Println(2, t.Kind(), pt.Kind(), g(), t.N, pt.c.Kind, pt.Z)
	x := ad(v)
	px := &x
	px.N = 30
	px.c.Kind = "ad"
	fmt.Println(3, x.Kind(), px.Kind(), x.N, x.c.d.Kind, v.N)
	y := tp{&v, 3}
	py := &y
	py.N = 40
	fmt.Println(4, y.Kind(), py.Kind(), v.N, py.c.Kind)

	l := lib.NewA()
	pl := &l
	pl.N++
	pl.C.D.Kind += "+"
	h := pl.Kind
	fmt.Println(5, l.Kind(), pl.Kind(), h(), l.N, l.C.Kind, lib.Show(l), lib.Show(pl))
	lt := ltop{l, 4}
	plt := &lt
	plt.N += 10
	plt.Tag += "!"
	fmt.Println(6, lt.Kind(), plt.Kind(), lt.N, plt.C.Kind, plt.Z, lib.Show(lt), lib.Show(plt))
	la := lad(l)
	pla := &la
	pla.N = 50
	pla.C.Kind = "lad"
	fmt.Println(7, la.Kind(), pla.Kind(), la.N, la.C.D.Kind, l.N, lib.Show(la))
	lp := ltp{&l, 5}
	plp := &lp
	plp.N = 60
	fmt.Println(8, lp.Kind(), plp.Kind(), l.N, plp.C.Kind, lib.Show(lp))
}
