package main

import "fmt"

type innerM struct{ Mark, other int }

type midM struct{ innerM }

func (m midM) Mark() string { return "mid" }

type baseM struct{ midM }

type overM baseM

type topM struct{ overM }

type top2M struct{ *topM }

type lowM struct{ Mark string }
type low2M struct{ lowM }
type low3M struct{ low2M }
type low4M struct{ low3M }
type low5M struct{ low4M }

// low5M's Mark field is deeper than the method
type bothM struct {
	low5M
	topM
}

type dtopM topM

type a9 struct{ innerM }
type a12M a9

func (a a12M) Mark() string { return "a12" }

type a15M struct{ a12M }
type a16M a15M
type a17M struct{ *a12M }

type markerM interface{ Mark() string }

func embeddedLocal() {
	var t topM
	t.innerM.Mark = 3
	p := &t
	p.other = 4
	p.innerM.Mark++
	fmt.Println(t.Mark(), p.Mark(), t.innerM.Mark, p.other)
	t2 := top2M{&t}
	p2 := &t2
	p2.other++
	fmt.Println(t2.Mark(), p2.Mark(), t2.innerM.Mark, p2.other, t.other)
	b := bothM{topM: t}
	pb := &b
	pb.other++
	pb.lowM.Mark = "low"
	fmt.Println(b.Mark(), pb.Mark(), pb.lowM.Mark, b.other)
	d := dtopM(t)
	pd := &d
	pd.other++
	fmt.Println(d.Mark(), pd.Mark(), pd.innerM.Mark, d.other)
	a := a15M{a12M{innerM{7, 8}}}
	pa := &a
	pa.other++
	e := a16M(a)
	pe := &e
	pe.other++
	fmt.Println(a.Mark(), pa.Mark(), a.innerM.Mark, a.other, e.Mark(), pe.Mark(), e.other)
	g := a17M{&a.a12M}
	pg := &g
	pg.other++
	pg.innerM.Mark++
	fmt.Println(g.Mark(), pg.Mark(), a.other, a.innerM.Mark)
	for _, m := range []markerM{t, p, t2, p2, b, pb, d, pd, a, pa, e, pe, g, pg} {
		fmt.Print(m.Mark(), " ")
	}
	fmt.Println()
	f := pg.Mark
	fmt.Println(f(), markerM.Mark(a))
}
