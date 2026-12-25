package main

import "fmt"

func id[T any](v T) T { return v }

type num interface{ ~int | ~string }
type structPtr[T any] interface{ *T }
type pair struct {
	A [2]int
	N int
}
type hasArr interface{ pair | int }

// a constraint that admits a struct with an array; a constraint that does not, first
func a[T num](v T) T { return id(struct{ V T }{v}).V }
func b[T hasArr](v T, mutate func(*T)) {
	p := id(struct{ V T }{v})
	d := id(p)
	mutate(&d.V)
	fmt.Println(p.V, d.V)
}
func a2[T num](v T) T { return id(&struct{ W T }{v}).W }
func b2[T hasArr](v T, mutate func(*T)) {
	p := id(&struct{ W T }{v})
	d := *p
	mutate(&d.W)
	fmt.Println(p.W, d.W)
}
func c2[T any](v T, mutate func(*T)) {
	p := id(&struct {
		X []T
		Y [2]T
		Z T
	}{[]T{v}, [2]T{v, v}, v})
	d := *p
	mutate(&d.Z)
	mutate(&d.Y[0])
	fmt.Println(p.Y, p.Z, d.Y, d.Z)
}
func main() {
	m := func(x *pair) { x.A[0] = 9 }
	fmt.Println(a(1), a2("s"))
	b(pair{[2]int{1, 2}, 3}, m)
	b2(pair{[2]int{1, 2}, 3}, m)
	b(4, func(x *int) { *x++ })
	c2([2]int{1, 2}, func(x *[2]int) { x[1] = 8 })
}
