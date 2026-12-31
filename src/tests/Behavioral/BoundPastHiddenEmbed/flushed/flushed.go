// Package flushed: the same further down, with results, and in generic and defined types.
package flushed

import (
	"fmt"

	"BoundPastHiddenEmbed/flushed/lib"
)

type sizer interface{ Size() int }
type defd lib.Close
type own struct{ c lib.Close }
type emb struct {
	*lib.Close
	x int
}

type stringer struct{ lib.Get[string] }

// Run runs it.
func Run() {
	f := lib.NewFlush()
	fmt.Println(f.Flush(1, 2))
	fmt.Println(f.Size())
	g := f.Flush
	fmt.Println(g())
	s := lib.NewSize()
	fmt.Println(s.Size())
	fmt.Println(s.Flush(9))
	var z sizer = s
	fmt.Println(z.Size())
	z = *s
	fmt.Println(z.Size())
	h := s.Size
	s.Flush(1)
	fmt.Println(h())
	q := lib.NewGet("q")
	fmt.Println(q.Get())
	k := q.Get
	fmt.Println(k())
	fmt.Println(stringer{q}.Get.Get())
	c := lib.NewClose("c")
	fmt.Println(c.Close(), c.Twice(), lib.Use(c), lib.Use(*c), c.Tag)
	d := defd(*c)
	fmt.Println(d.Close(), lib.Use(d))
	o := own{*c}
	fmt.Println(o.c.Close(), emb{c, 1}.Close.Close())
	defer fmt.Println(o.c.Close())
	defer c.Close()
	x := (*lib.Close).Close
	y := lib.Close.Close
	fmt.Println(x(c), y(*c))
	var a any = c
	_, ok := a.(interface{ Close() string })
	fmt.Println(ok)
	var n lib.Close
	defer func() { fmt.Println(recover() != nil) }()
	w := n.Close
	fmt.Println("no", w != nil)
}
