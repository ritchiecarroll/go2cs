package main

import "fmt"

type I interface{ M(x int) string }

type dog struct{ n int }

func (d dog) M(x int) string { return fmt.Sprint("dog ", d.n, x) }

type A struct {
	I
	n int
}
type B struct {
	*A
	m int
}
type C struct {
	*B
	id int
}
type D struct {
	B
	id int
}
type E B
type F struct {
	*E
	id int
}
type G struct {
	E
	id int
}

func main() {
	a := &A{dog{1}, 1}
	b := B{a, 2}
	pb := &b
	fmt.Println(b.M(1), pb.M(2))
	c := C{pb, 3}
	pc := &c
	fmt.Println(c.M(1), pc.M(2))
	d := D{b, 3}
	pd := &d
	fmt.Println(d.M(1), pd.M(2))
	e := E(b)
	pe := &e
	fmt.Println(e.M(1), pe.M(2))
	f := F{pe, 4}
	pf := &f
	fmt.Println(f.M(1), pf.M(2))
	g := G{e, 4}
	pg := &g
	fmt.Println(g.M(1), pg.M(2))
	for _, i := range []I{a, b, pb, c, pc, d, pd, e, pe, f, pf, g, pg} {
		fmt.Println(i.M(3))
	}
}
