package main

import "fmt"

// A plain copy in generic code, then the variable it came from is written whole or in part.
type rec struct {
	a [2]int
	s string
}
type hold[E any] struct {
	V E
	n int
}
type deep[E any] struct{ h hold[E] }

func plain[E any](x, y E) []E             { o := x; x = y; return []E{o} }
func plainRet[E any](x, y E) (o E)        { o = x; x = y; return }
func plainOne[E any](x, y E) E            { o := x; x = y; return o }
func whole[E any](x, y hold[E]) []hold[E] { o := x; x = y; return []hold[E]{o} }
func wholeOne[E any](x, y hold[E]) hold[E] {
	o := x
	x = y
	return o
}
func field[E any](x hold[E], e E) []hold[E]        { o := x; x.V = e; return []hold[E]{o} }
func fieldOut[E any](x hold[E], e E) []E           { o := x.V; x.V = e; return []E{o} }
func fieldWhole[E any](x, y hold[E]) []E           { o := x.V; x = y; return []E{o} }
func swapped[E any](x, y E) []E                    { o := x; x, y = y, x; return []E{o} }
func swappedH[E any](x, y hold[E]) []hold[E]       { o := x; x, y = y, x; return []hold[E]{o} }
func mapped[E any](x, y hold[E]) map[int]hold[E]   { o := x; x = y; return map[int]hold[E]{1: o} }
func deepWhole[E any](x, y deep[E]) []deep[E]      { o := x; x = y; return []deep[E]{o} }
func deepField[E any](x deep[E], y hold[E]) []hold[E] { o := x.h; x.h = y; return []hold[E]{o} }
func deepLeaf[E any](x deep[E], e E) []hold[E]     { o := x.h; x.h.V = e; return []hold[E]{o} }
func local[E any](a, b E) []E {
	var x E = a
	o := x
	x = b
	return []E{o}
}
func arr[E any](a, b E) [][2]E {
	x := [2]E{a, a}
	o := x
	x[0] = b
	return [][2]E{o}
}
func arrWhole[E any](a, b E) [][2]E {
	x, y := [2]E{a, a}, [2]E{b, b}
	o := x
	x = y
	return [][2]E{o}
}
func arrElem[E any](a, b E) []E {
	x := [2]E{a, a}
	o := x[0]
	x[0] = b
	return []E{o}
}
func arrElemWhole[E any](a, b E) []E {
	x, y := [2]E{a, a}, [2]E{b, b}
	o := x[1]
	x = y
	return []E{o}
}
func loop[E any](xs []E, y E) (r []E) {
	for i, x := range xs {
		o := x
		x = y
		xs[i] = y
		r = append(r, o)
	}
	return
}
func two[E any](x, y, z E) []E { a := x; x = y; b := x; x = z; return []E{a, b, x} }
func cond[E any](x, y E, c bool) []E {
	o := x
	if c {
		x = y
	}
	return []E{o, x}
}
func closure[E any](x, y E) []E { o := x; func() { x = y }(); return []E{o} }
func typed[E ~[2]int](x, y E) []E { o := x; x[0] = 7; return []E{o, x, y} }
func typedWhole[E ~[2]int](x, y E) []E { o := x; x = y; return []E{o, x} }

func run[E any](name string, a, b func() E) {
	fmt.Println(name, "plain", plain(a(), b()), plainRet(a(), b()), plainOne(a(), b()))
	H := func(f func() E) hold[E] { return hold[E]{V: f(), n: 1} }
	fmt.Println(name, "whole", whole(H(a), H(b)), wholeOne(H(a), H(b)))
	fmt.Println(name, "field", field(H(a), b()), fieldOut(H(a), b()), fieldWhole(H(a), H(b)))
	fmt.Println(name, "swapped", swapped(a(), b()), swappedH(H(a), H(b)))
	fmt.Println(name, "mapped", mapped(H(a), H(b)))
	fmt.Println(name, "deep", deepWhole(deep[E]{H(a)}, deep[E]{H(b)}), deepField(deep[E]{H(a)}, H(b)), deepLeaf(deep[E]{H(a)}, b()))
	fmt.Println(name, "local", local(a(), b()))
	fmt.Println(name, "arr", arr(a(), b()), arrWhole(a(), b()), arrElem(a(), b()), arrElemWhole(a(), b()))
	fmt.Println(name, "loop", loop([]E{a(), a()}, b()))
	fmt.Println(name, "two", two(a(), b(), a()), cond(a(), b(), true), closure(a(), b()))
}

func main() {
	run("array", func() [2]int { return [2]int{1, 2} }, func() [2]int { return [2]int{8, 9} })
	run("struct", func() rec { return rec{[2]int{1, 2}, "a"} }, func() rec { return rec{[2]int{8, 9}, "b"} })
	run("nested", func() [2][2]int { return [2][2]int{{1, 2}, {3, 4}} }, func() [2][2]int { return [2][2]int{{8, 9}, {6, 7}} })
	run("int", func() int { return 1 }, func() int { return 8 })
	fmt.Println(typed([2]int{1, 2}, [2]int{8, 9}), typedWhole([2]int{1, 2}, [2]int{8, 9}))
}
