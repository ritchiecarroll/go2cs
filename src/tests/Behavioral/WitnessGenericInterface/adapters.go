package main

import (
	"fmt"

	"WitnessGenericInterface/ctrl"
	"WitnessGenericInterface/lib"
)

type chained struct{ hs []lib.Handler[*pod] }

func (c *chained) OnAdd(o *pod) {
	for _, h := range c.hs {
		h.OnAdd(o)
	}
}

func (c *chained) With(h lib.Handler[*pod]) lib.Chain[*pod] {
	c.hs = append(c.hs, h)
	return c
}

func adapters() {
	p := &pod{"p"}
	mark := lib.HandlerFunc[*pod](func(o *pod) { o.name += "+" })
	show := lib.HandlerFunc[item](func(o item) { fmt.Println("show", o.name) })

	fmt.Println(lib.Handlers[*pod]{"a": mark, "b": mark}.All(p), p.name)
	lib.Both[*pod, item](mark, show, p, item{"both"})

	var c lib.Chain[*pod] = &chained{}
	c.With(mark).With(mark).OnAdd(p)
	fmt.Println(p.name)

	fmt.Println(lib.Locally(p), lib.Locally(item{"i"}))

	var h lib.HandlerOf[*pod] = c
	h.OnAdd(p)
	var v lib.HandlerOf[item] = show
	v.OnAdd(item{"alias"})

	fmt.Println(len(ctrl.Stored(p, p).List()), lib.Names[item](ctrl.Stored(item{"s"})))
	var ps lib.Lister[*pod] = &lib.Mem[*pod]{}
	var is lib.Lister[item] = &lib.Mem[item]{}
	fmt.Println(len(ps.List()), len(is.List()))

	b := lib.Box[*pod]{V: p}
	m := lib.Boxes[item]{"a": {V: item{"a"}}}
	a := m["a"]
	fmt.Println(b.Name(), a.Name())
}
