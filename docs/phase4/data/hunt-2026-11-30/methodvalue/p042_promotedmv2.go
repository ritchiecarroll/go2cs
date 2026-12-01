package main

import "fmt"

type Getter interface{ Get() int }

type C struct{ n int }

func (c C) Get() int  { return c.n }
func (c *C) Inc()     { c.n++ }
func (c *C) PGet() int { return c.n }

type WI struct{ Getter }

type L1 struct{ C }
type L2 struct{ L1 }

type P2 struct{ *L1 }

func main() {
	wi := WI{C{1}}
	f := wi.Get
	wi.Getter = C{2}
	fmt.Println(f(), wi.Get())
	l2 := L2{L1{C{3}}}
	g := l2.Get
	h := l2.Inc
	l2.n = 30
	h()
	fmt.Println(g(), l2.n)
	p2 := P2{&L1{C{4}}}
	k := p2.Get
	pg := p2.PGet
	p2.n = 40
	fmt.Println(k(), pg())
	pl := &l2
	q := pl.L1.Get
	pl.n = 300
	fmt.Println(q())
}
