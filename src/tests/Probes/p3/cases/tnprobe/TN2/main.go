package main

import (
	"fmt"
	"reflect"

	"P3TN2/lib"
)

type Label struct{ L string }

func (l *Label) Set(s string) { l.L = s }

func main() {
	var b lib.Box[Label, *Label]
	b.Put("x")
	var t lib.Tagged[lib.Item, *lib.Item]
	var u lib.Tagged[Label, *Label]
	var l lib.List[Label, *Label]
	fmt.Printf("%T\n%T\n%T\n%T\n%T\n", b, t, u, l, lib.Made())
	fmt.Printf("%#v\n", b)
	fmt.Println(reflect.TypeOf(u).Name(), reflect.TypeOf(&b))
}
