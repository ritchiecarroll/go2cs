package main

import (
	"fmt"

	"P3G2/lib"
)

type Tl struct{ N int }

type OverMap lib.Box[map[string]*Tl]

type OverFunc lib.Box[func(*Tl) int]

type OverNested lib.Box[lib.Box[*Tl]]

type OverChan lib.Box[chan *Tl]

type OverTwo lib.Two[int, *Tl]

type OverPtrPtr lib.Box[**Tl]

type OverPtrBox lib.Box[*lib.Box[int]]

func main() {
	var m OverMap
	m.Val = map[string]*Tl{"k": {1}}
	m.Tag = "m"
	var f OverFunc
	f.Val = func(t *Tl) int { return t.N + 1 }
	f.Tag = "f"
	var n OverNested
	n.Val.Val = &Tl{3}
	n.Val.Tag = "inner"
	n.Tag = "n"
	var c OverChan
	c.Val = make(chan *Tl, 1)
	c.Val <- &Tl{4}
	c.Tag = "c"
	var t OverTwo
	t.First = 6
	t.Second = &Tl{7}
	var pp OverPtrPtr
	inner := &Tl{8}
	pp.Val = &inner
	pp.Tag = "pp"
	var pb OverPtrBox
	pb.Val = &lib.Box[int]{Val: 9, Tag: "nine"}
	pb.Tag = "pb"
	fmt.Println(m.Tag, m.Val["k"].N, f.Tag, f.Val(&Tl{1}), n.Tag, n.Val.Tag, n.Val.Val.N)
	fmt.Println(c.Tag, (<-c.Val).N, t.First, t.Second.N, pp.Tag, (*pp.Val).N, pb.Tag, pb.Val.Val, pb.Val.Tag)
	q := &t
	q.Second.N++
	fmt.Println(t.Second.N, lib.Two[int, *Tl](t).Second.N)
}
