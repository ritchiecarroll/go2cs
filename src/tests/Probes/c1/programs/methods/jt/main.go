package main

import (
	"fmt"

	"jt/lib"
)

func show[T any](v T) T            { fmt.Println("own", v); return v }
func pair[T any](a, b T) []T       { return []T{a, b} }
func eq[T comparable](a, b T) bool { return a == b }

type box[T any] struct{ v T }

var pkg = struct{ X int }{7}

func main() {
	v := struct{ X int }{1}
	w := lib.Make()
	h := lib.Holder{F: v}
	fmt.Println(lib.Show(v), lib.Show(w), lib.Show(h.F), lib.Show(pkg))
	fmt.Println(show(v), show(w), show(h.F), show(lib.Make()))
	fmt.Println(pair(v, w), pair(w, v), lib.Pair(v, h.F), lib.Pair(h.F, pkg))
	fmt.Println(eq(v, w), eq(w, h.F), lib.Eq(v, lib.Make()))
	fmt.Println(lib.Ptr(&v), lib.Ptr(&w), lib.Ptr(&h.F))
	fmt.Println(lib.Sl([]struct{ X int }{v}), lib.Sl(pair(w, w)))
	fmt.Println(box[struct{ X int }]{w}, box[struct{ X int }]{v}.v == w)
	x := lib.Show(v)
	x = w
	x = show(h.F)
	var y struct{ X int } = lib.Show(w)
	y = pair(v, w)[1]
	lib.Take(lib.Show(v))
	lib.Take(show(w))
	fmt.Println(x, y)
	fmt.Println(lib.Show[struct{ X int }](w), show[struct{ X int }](lib.Make()))
}
