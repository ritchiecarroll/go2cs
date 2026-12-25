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
type e struct{ lib.PubDef }

func main() {
	v := b{lib.NewPubDef(), o4{o3{o2{o1{9}}}}}
	q := &v
	v.ID = 20
	fmt.Println(q.ID, v.ID, v.o4.ID)
	q.ID = 21
	fmt.Println(v.ID, v.o4.ID)
}
