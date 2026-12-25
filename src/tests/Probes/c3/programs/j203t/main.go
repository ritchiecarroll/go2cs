package main

import "fmt"

type gen[E any] struct{ V E }
type oth[E any] struct{ V E }

func viaLocal[E any](x gen[E], set func(*E, int)) []oth[E] {
	t := oth[E](x)
	set(&x.V, 100)
	return []oth[E]{t}
}
func assignIn[E any](x gen[E], y E) []oth[E] {
	t := oth[E](x)
	x.V = y
	return []oth[E]{t}
}
func swapIn[E any](x, y gen[E]) (oth[E], gen[E], gen[E]) {
	t := oth[E](x)
	x, y = y, x
	return t, x, y
}
func index[E any](x gen[[2]E], v E) map[int]oth[[2]E] {
	t := oth[[2]E](x)
	x.V[0] = v
	return map[int]oth[[2]E]{1: t}
}

func main() {
	g := gen[[2]int]{[2]int{1, 2}}
	fmt.Println(viaLocal(g, func(p *[2]int, n int) { p[0] = n }), g)
	fmt.Println(assignIn(g, [2]int{8, 9}), g)
	fmt.Println(swapIn(g, gen[[2]int]{[2]int{3, 4}}))
	fmt.Println(index(gen[[2]string]{[2]string{"a", "b"}}, "c"))
}
