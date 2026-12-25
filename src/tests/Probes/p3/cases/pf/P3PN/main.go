package main

import (
	"fmt"

	"P3PN/lib"
)

type A14 struct {
	lib.Inner
	Seq int
}

type AD17 A14

func (v AD17) Info() string { return "method:" + v.Inner.Info }

// one step: the field again.
type one AD17

// three steps.
type two one
type three two

// across packages: lib.MD's method is not x's; Info is the field.
type x lib.MD

func main() {
	a := AD17{lib.Inner{"a"}, 1}
	fmt.Println(1, a.Info(), a.Seq)
	o := one(a)
	o.Info += "+"
	fmt.Println(2, o.Info, o.Seq, AD17(o).Info())
	t := three(o)
	t.Info += "3"
	t.Seq = 9
	fmt.Println(3, t.Info, t.Seq, AD17(t).Info())
	v := x(lib.NewMD("m"))
	v.Info += "x"
	fmt.Println(4, v.Info, v.Seq, lib.MD(v).Info())
	pv := &v
	pv.Info += "p"
	fmt.Println(5, pv.Info, lib.MD(*pv).Info())
}
