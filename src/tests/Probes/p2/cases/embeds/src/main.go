package main

import "fmt"

type inner struct{ Mark int }

type wrap struct{ inner }

type named wrap

func (n named) Mark() string { return "method" }

type outer named
type outer2 outer

type ptrs struct{ *inner }
type pnamed ptrs

func (n *pnamed) Mark() string { return "pmethod" }

type pouter pnamed

type own struct{ inner }

func (o own) Mark() string { return "own" }

type over own

func main() {
	n := named{inner{1}}
	fmt.Println(n.Mark(), n.inner.Mark)
	o := outer(n)
	o.Mark++
	p := &o
	p.Mark++
	*(&o.Mark) += 1
	q := &p.Mark
	*q++
	fmt.Println(o.Mark, p.Mark, named(o).Mark(), o)
	o2 := outer2(o)
	o2.Mark++
	fmt.Println(o2.Mark, o.Mark)
	po := pouter{&inner{5}}
	po.Mark++
	pp := &po
	pp.Mark++
	r := &pp.Mark
	*r++
	pn := pnamed(po)
	fmt.Println(po.Mark, pp.Mark, pn.Mark())
	v := over{inner{7}}
	v.Mark++
	pv := &v
	pv.Mark++
	*(&v.Mark) += 1
	fmt.Println(v.Mark, own(v).Mark())
}
