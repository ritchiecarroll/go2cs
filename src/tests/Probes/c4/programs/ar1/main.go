package main

import (
	"fmt"

	"example.com/ar1/lib"
)

type namer interface{ Name() string }
type whoer interface{ Who() string }
type said string

func (s said) Name() string { return "said " + string(s) }
func (s said) Who() string  { return "said who " + string(s) }

type both interface {
	namer
	whoer
}

// methods declared through the alias, and through both names
type over struct{ both }
type alias = over

func (o alias) Name() string { return "alias.Name" }
func (o *over) Who() string  { return "*over.Who" }

type byAlias struct{ alias }
type byName struct{ over }
type byPtr struct{ *alias }
type byPtrName struct{ *over }
type mid struct{ both }
type third struct {
	mid
	*empty
	*alias
}
type empty struct{}

// a chain, a generic alias, a keyword, a local alias, an alias named like a method's type
type chain = alias
type byChain struct{ chain }
type box[T any] struct{ v T }

func (b *box[T]) Name() string { return fmt.Sprintf("*box[%T]", b.v) }
func (b box[T]) Who() string   { return fmt.Sprintf("box[%T]", b.v) }

type strBox = box[string]
type mapBox = box[map[string][]lib.Namer]
type genBox[T any] = box[T]
type byStr struct{ strBox }
type byStrP struct{ *strBox }
type byMap struct{ *mapBox }
type byGen struct{ genBox[int] }
type byGenP struct{ *genBox[said] }
type genOuter[T any] struct{ genBox[T] }
type genOuterP[T any] struct{ *genBox[T] }
type object struct{ both }

func (object) Name() string { return "object" }

type lock = object
type byLock struct{ lock }
type byLockP struct {
	mid
	*empty
	*lock
}

func show(id string, vs ...any) {
	fmt.Print(id)
	for _, v := range vs {
		if n, ok := v.(namer); ok {
			fmt.Print(" ", n.Name())
		} else {
			fmt.Print(" -")
		}
		if w, ok := v.(whoer); ok {
			fmt.Print(" ", w.Who())
		} else {
			fmt.Print(" -")
		}
		fmt.Print(" |")
	}
	fmt.Println()
}

func main() {
	o := over{said("s")}
	a, n, p, q, c := byAlias{o}, byName{o}, byPtr{&o}, byPtrName{&o}, byChain{o}
	th := third{mid: mid{said("m")}, alias: &o}
	show("alias", a, &a)
	show("name", n, &n)
	show("ptr", p, &p)
	show("ptrname", q, &q)
	show("chain", c, &c)
	show("third", th, &th)
	var i namer = a
	var ip both = &a
	var it both = &th
	var iq namer = th
	var ic both = &c
	fmt.Println(i.Name(), ip.Name(), ip.Who(), it.Name(), it.Who(), iq.Name(), ic.Name(), ic.Who())
	s, sp, m, g, gp := byStr{}, byStrP{&strBox{}}, byMap{&mapBox{}}, byGen{}, byGenP{&genBox[said]{}}
	show("str", s, &s)
	show("strp", sp, &sp)
	show("map", m, &m)
	show("gen", g, &g)
	show("genp", gp, &gp)
	var j both = &s
	var k both = sp
	var l both = m
	var gi both = &g
	var gj both = gp
	fmt.Println(j.Name(), j.Who(), k.Name(), l.Name(), gi.Name(), gi.Who(), gj.Name())
	go1, go2 := genOuter[int]{}, genOuterP[int]{&box[int]{}}
	var gk both = &go1
	var gl both = go2
	fmt.Println(gk.Name(), gk.Who(), gl.Name(), gl.Who())
	b := byLock{object{said("b")}}
	bp := byLockP{mid: mid{said("m")}, lock: &object{said("b")}}
	show("lock", b, &b)
	show("lockp", bp, &bp)
	var bi both = &b
	var bj namer = bp
	fmt.Println(bi.Name(), bi.Who(), bj.Name())
	x := lib.Out{OverA: lib.OverA{Namer: said("x")}}
	y := lib.OutP{OverA: &lib.OverA{Namer: said("y")}}
	show("lib", x, &x, y, &y)
	z := struct{ lib.OverA }{lib.Over{Namer: said("z")}}
	show("unnamed", &z)
}
