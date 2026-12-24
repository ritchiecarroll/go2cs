// A field promoted from another package's defined type (`type Def Base`), selected through a pointer to the struct that
// embeds it. The box's field property ranked the embeds by the fields it saw, and it saw none in Def: a deeper field of
// the name was read and written in its place, with no message, and without a deeper one the selection did not build
// (CS1929). Every selection below is of the shallower field, and each line prints the deeper one, which stays empty.
package main

import (
	"fmt"

	"BoxedForeignDefinedEmbed/lib"
)

type low struct{ Name, Tag, Item string }
type deep struct{ low }
type deeper struct{ deep }

// over is the package's own defined type over lib's.
type over lib.Def

type value struct {
	deep
	lib.Def
}

type pointer struct {
	deep
	*lib.Def
}

type twice struct {
	deep
	lib.DefDef
}

type promoted struct {
	deeper
	lib.Mid
}

type embedded struct {
	deeper
	lib.DefWrap
}

type generic struct {
	deep
	lib.DefGen
}

type local struct {
	deep
	over
}

type farther struct {
	lib.Far
	lib.Def
}

type mid struct{ lib.Def }

type through struct {
	deeper
	mid
}

type alone struct{ lib.Def }

type aloneIn struct{ lib.DefWrap }

func main() {
	v := &value{}
	v.Name = "w"
	fmt.Printf("value %q %q %q\n", v.Name, v.Def.Name, v.deep.Name)
	at := &v.Name
	*at += "x"
	fmt.Printf("address %q %q %q\n", v.Name, v.Def.Name, v.deep.Name)

	p := &pointer{Def: &lib.Def{}}
	p.Name = "w"
	fmt.Printf("pointer %q %q %q\n", p.Name, p.Def.Name, p.deep.Name)

	t := &twice{}
	t.Name = "w"
	fmt.Printf("twice %q %q %q\n", t.Name, t.DefDef.Name, t.deep.Name)

	m := &promoted{}
	m.Name = "w"
	fmt.Printf("promoted %q %q %q\n", m.Name, m.Mid.Name, m.deeper.Name)

	e := &embedded{}
	e.Tag = "w"
	fmt.Printf("embedded %q %q %q %q\n", e.Tag, e.In.Tag, e.DefWrap.Tag, e.deeper.Tag)

	g := &generic{}
	g.Item = "w"
	fmt.Printf("generic %q %q %q\n", g.Item, g.DefGen.Item, g.deep.Item)

	l := &local{}
	l.Name = "w"
	fmt.Printf("local %q %q %q\n", l.Name, l.over.Name, l.deep.Name)

	f := &farther{}
	f.Name = "w"
	fmt.Printf("farther %q %q %q\n", f.Name, f.Def.Name, f.Far.Name)

	h := &through{}
	h.Name = "w"
	fmt.Printf("through %q %q %q\n", h.Name, h.mid.Name, h.deeper.Name)

	a := &alone{}
	a.Name += "w"
	fmt.Printf("alone %q %q\n", a.Name, a.Def.Name)

	i := &aloneIn{}
	i.In.Tag = "v"
	i.Tag += "w"
	fmt.Printf("aloneIn %q %q\n", i.Tag, i.DefWrap.In.Tag)
}
