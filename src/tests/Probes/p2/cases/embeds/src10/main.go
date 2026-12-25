package main

import (
	"fmt"

	"example.com/probe/lib"
)

type o1 struct{ ID int }
type o2 struct{ o1 }
type o3 struct{ o2 }
type o4 struct{ o3 }
type b struct {
	lib.PubDef
	o4
}
type c struct {
	lib.Pub
	o4
}
type d struct {
	lib.PtrDef
	o4
}
type e struct{ lib.PubDef }

func main() {
	v := b{lib.NewPubDef(), o4{o3{o2{o1{9}}}}}
	q := &v
	v.ID = 20
	fmt.Println(q.ID, v.ID, v.o4.ID)
	q.ID = 21
	q.V++
	fmt.Println(q.ID, v.ID, v.Get(), v.o4.ID, q.V)
	w := c{}
	r := &w
	r.ID = 5
	w.ID++
	fmt.Println(r.ID, w.ID, w.o4.ID)
	x := d{PtrDef: lib.NewPtrDef()}
	s := &x
	s.ID = 5
	x.ID++
	fmt.Println(s.ID, x.ID, x.o4.ID)
	y := e{lib.NewPubDef()}
	t := &y
	t.ID++
	fmt.Println(t.ID, y.ID)
	pd := lib.NewPubDef()
	u := &pd
	u.ID++
	fmt.Println(u.ID, u.Get())
}
