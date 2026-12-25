package main

import (
	"fmt"

	"P3PQ/lib"
)

type M struct {
	*lib.B19
	extra int
}

func main() {
	v := lib.NewB19()
	out := v.Kind()
	f := v.Kind
	out += "/" + f()
	fmt.Println(1, out, v.Rank, v.ID)
	w := lib.NewBD18()
	g := w.Kind
	fmt.Println(2, w.Kind(), g())
	m := M{lib.NewB19(), 1}
	h := m.Kind
	m.Rank++
	fmt.Println(3, m.Kind(), h(), m.Rank, m.AD16.Kind)
	fs := []func() string{v.Kind, w.Kind, m.Kind}
	me := (*lib.B19).Kind
	fmt.Println(5, me(v))
	for i, fn := range fs {
		fmt.Println(4, i, fn())
	}
}
