package main

import (
	"fmt"

	"example/q2/al"
	"example/q2/lib"
)

type T struct{ s string }

func (t *T) Do() string { return t.s }

type V struct{}

func (V) Do() string { return "v" }

func own(d lib.Doer) string { return "o" + d.Do() }

func main() {
	t := &T{"x"}
	var a lib.Doer = t
	var b al.Runner = t
	fmt.Println(a.Do(), b.Do(), own(t), al.Take(t), a == b, own(V{}), al.Take(V{}), al.Take(&V{}), own(&V{}))
	list := []al.Runner{t, V{}}
	l2 := []lib.Doer{t, V{}}
	fmt.Println(len(list), l2[1].Do())
}
