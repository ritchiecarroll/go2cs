package main

import "fmt"

type C struct{ n int }

func (c C) Get() int { return c.n }

type I interface{ Get() int }

type SI struct{ I }

type WP struct{ *SI }

type Deep struct{ V2 }
type V2 struct{ p *C }

func (v V2) Get() int { return v.p.n }

func main() {
	psi := &SI{C{1}}
	fpsi := psi.Get
	direct := psi.Get()
	psi.I = C{2}
	wp := WP{&SI{C{1}}}
	fwp := wp.Get
	wp.I = C{2}
	wp2 := WP{&SI{C{1}}}
	fwp2 := wp2.Get
	wp2.SI = &SI{C{3}}
	fmt.Println(fpsi(), direct, fwp(), fwp2())

	var nilp *SI
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	f := nilp.Get
	fmt.Println("bound")
	_ = f
}
