package main

import "fmt"

func id[T any](v T) T { return v }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

// first lifts struct{ V T } under a numeric constraint: its copy needs no array clone.
func first[T ~int | ~float64](v T) T {
	p := id(&struct{ V T }{v})
	c := *p
	c.V += 1
	return p.V + c.V
}

// second lifts the same text under any: T can be an array, and a copy of the struct copies the array.
func second[T any](v T, mutate func(*T)) (T, T) {
	p := id(&struct{ V T }{v})
	c := *p
	mutate(&c.V)
	return p.V, c.V
}

// third passes the struct by value through a generic call and changes the copy.
func third[T any](v T, mutate func(*T)) (T, T) {
	p := id(&struct{ V T }{v})
	d := id(*p)
	mutate(&d.V)
	return p.V, d.V
}

type grid struct{ cells [2]int }

func main() {
	line(1, first(1), first(2.5))
	a, b := second([2]int{1, 2}, func(x *[2]int) { x[0] = 9 })
	line(2, a, b)
	s, t := second("s", func(x *string) { *x += "!" })
	line(3, s, t)
	g, h := second(grid{[2]int{3, 4}}, func(x *grid) { x.cells[1] = 8 })
	line(4, g, h)
	m, n := third([2][2]int{{1, 2}, {3, 4}}, func(x *[2][2]int) { x[1][1] = 7 })
	line(5, m, n)
}
