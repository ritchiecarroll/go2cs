package main

import (
	"fmt"

	"example/q8/lib"
)

type own lib.Pt

type big lib.Big

func (o *own) bump() { (*lib.Pt)(o).Set(5) }

func main() {
	var o own
	o.bump()
	c := o
	c.bump()
	(*lib.Pt)(&c).Set(9)
	fmt.Println(lib.Pt(o).Sum(), lib.Pt(c).Sum(), o == c, o == own(lib.Pt(o)))
	o.N = 3
	var b big
	b.N = 2
	d := b
	d.Set(1)
	fmt.Println(o.N, b.Sum(), d.Sum(), lib.Big(d).N)
}
