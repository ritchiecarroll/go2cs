package main

import (
	"fmt"

	"P3PW/lib"
)

// the field, two embeds down: Over has no method Kind.
type top struct{ lib.Over }

// the method, one embed down.
type top2 struct{ lib.Base }

// the field, through a pointer.
type top3 struct{ *lib.Over }

// Over2's method set has Tag: the method.
type top4 struct{ lib.Over2 }

// a type of main over lib.Base: the field again.
type mine lib.Base
type top5 struct{ mine }

type Tagger interface{ Tag() string }

func main() {
	a := top{lib.Over(lib.NewBase("a"))}
	a.Kind += "+"
	a.Seq++
	fmt.Println(1, a.Kind, a.Seq, lib.Base(a.Over).Kind())
	b := top2{lib.NewBase("b")}
	b.Inner.Kind += "+"
	f := b.Kind
	fmt.Println(2, b.Kind(), f(), b.Seq)
	o := lib.Over(lib.NewBase("c"))
	c := top3{&o}
	c.Kind += "+"
	pc := &c
	pc.Kind += "p"
	fmt.Println(3, c.Kind, o.Kind, pc.Seq)
	d := top4{lib.Over2(lib.NewHolder("d"))}
	var tg Tagger = d
	d.Inner2.Tag += "+"
	fmt.Println(4, d.Tag(), tg.Tag(), d.Deeper.Tag, d.Over2.Tag())
	e := top5{mine(lib.NewBase("e"))}
	e.Kind += "+"
	pe := &e
	pe.Kind += "p"
	fmt.Println(5, e.Kind, pe.Kind, lib.Base(e.mine).Kind())
}
