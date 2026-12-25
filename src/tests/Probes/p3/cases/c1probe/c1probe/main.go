package main

import (
	"fmt"

	"ShapeWitnessForeignElement/elem"
	"ShapeWitnessForeignElement/inst1"
	"ShapeWitnessForeignElement/inst2"
	"ShapeWitnessForeignElement/shape"
)

// local is an element of a third assembly.
type local struct{ n int }

func (l *local) Name() string     { return fmt.Sprint("local:", l.n) }
func (l *local) SetName(s string) { l.n = len(s) }

func main() {
	i, o := elem.Item{N: "i"}, shape.Own{N: "o"}
	for _, s := range inst1.All(i, o) {
		fmt.Println(s)
	}
	fmt.Println(inst1.Erased(i), inst2.Some(i))
	l := local{n: 7}
	fmt.Println(shape.Lit(l), shape.FwdNamed(l), shape.Pair(l, i), shape.Set(l, "abc"), shape.ViaPtr(&l), shape.Erased(l))
	fmt.Println(shape.Names([]*local{&l, {n: 9}}), shape.Loop([]local{{1}, {2}}), shape.Home())
	fmt.Println(i.N, o.N, l.n)
}
