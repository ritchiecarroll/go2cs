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

func main() {
	v := b{}
	v.ID = 20
	q := &v
	q.PubDef.ID++
	fmt.Println(v.ID, v.o4.ID)
}
