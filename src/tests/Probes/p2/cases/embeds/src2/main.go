package main

import "fmt"

type inner struct{ Mark, other int }

type mid struct{ inner }

func (m mid) Mark() string { return "mid" }

type base struct{ mid }

type over base

type top struct{ over }

type top2 struct{ *top }

type low struct{ Mark string }
type low2 struct{ low }
type low3 struct{ low2 }
type low4 struct{ low3 }
type low5 struct{ low4 }

// low5's Mark field is deeper than the method
type both struct {
	low5
	top
}

type dtop top

type a9 struct{ inner }
type a12 a9

func (a a12) Mark() string { return "a12" }

type a15 struct{ a12 }
type a16 a15
type a17 struct{ *a12 }

type marker interface{ Mark() string }

func main() {
	var t top
	t.inner.Mark = 3
	p := &t
	p.other = 4
	p.inner.Mark++
	fmt.Println(t.Mark(), p.Mark(), t.inner.Mark, p.other)
	t2 := top2{&t}
	p2 := &t2
	p2.other++
	fmt.Println(t2.Mark(), p2.Mark(), t2.inner.Mark, p2.other, t.other)
	b := both{top: t}
	pb := &b
	pb.other++
	pb.low.Mark = "low"
	fmt.Println(b.Mark(), pb.Mark(), pb.low.Mark, b.other)
	d := dtop(t)
	pd := &d
	pd.other++
	fmt.Println(d.Mark(), pd.Mark(), pd.inner.Mark, d.other)
	a := a15{a12{inner{7, 8}}}
	pa := &a
	pa.other++
	e := a16(a)
	pe := &e
	pe.other++
	fmt.Println(a.Mark(), pa.Mark(), a.inner.Mark, a.other, e.Mark(), pe.Mark(), e.other)
	g := a17{&a.a12}
	pg := &g
	pg.other++
	pg.inner.Mark++
	fmt.Println(g.Mark(), pg.Mark(), a.other, a.inner.Mark)
	for _, m := range []marker{t, p, t2, p2, b, pb, d, pd, a, pa, e, pe, g, pg} {
		fmt.Print(m.Mark(), " ")
	}
	fmt.Println()
	f := pg.Mark
	fmt.Println(f(), marker.Mark(a))
}
