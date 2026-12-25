package main

import "fmt"

func id[T any](v T) T { return v }

func small[T ~int](v T) T {
	p := id(&struct{ V T }{v})
	c := *p
	c.V++
	return p.V + c.V
}

func arr[T any](v T, mutate func(*T)) (T, T) {
	p := id(&struct{ V T }{v})
	d := id(*p)
	mutate(&d.V)
	return p.V, d.V
}

func arr2[T any](v T, mutate func(*T)) (T, T, T) {
	s := struct{ V T }{v}
	d := s
	mutate(&d.V)
	e := id(s)
	mutate(&e.V)
	return s.V, d.V, e.V
}

func kv[K comparable, V any](k K, v V) string {
	p := id(&struct {
		A K
		B V
	}{k, v})
	return fmt.Sprint(p.A, p.B)
}

func vk[V any, K comparable](k K, v V) string {
	p := id(&struct {
		A K
		B V
	}{k, v})
	q := id(struct {
		A K
		B V
	}{k, v})
	return fmt.Sprint(p.A, p.B, q.A, q.B)
}

func rev[K comparable, V any](k K, v V) string {
	p := id(&struct {
		B V
		A K
	}{v, k})
	return fmt.Sprint(p.A, p.B)
}

func rev2[V any, K comparable](k K, v V) string {
	p := id(&struct {
		B V
		A K
	}{v, k})
	return fmt.Sprint(p.A, p.B)
}

func three[A, B, C any](a A, b B, c C) string {
	p := id(&struct {
		X C
		Y A
		Z []C
		W map[string]A
	}{c, a, []C{c}, map[string]A{"k": a}})
	return fmt.Sprint(p.X, p.Y, p.Z, p.W, b)
}

func three2[C, A any](a A, c C) string {
	p := id(&struct {
		X C
		Y A
		Z []C
		W map[string]A
	}{c, a, []C{c}, map[string]A{"k": a}})
	return fmt.Sprint(p.X, p.Y, p.Z, p.W)
}

func ptr[P interface{ *T }, T any](p P) string {
	s := id(&struct{ V P }{p})
	return fmt.Sprint(s.V != nil, *s.V)
}

func plain[P any](p P) string {
	s := id(&struct{ V P }{p})
	return fmt.Sprint(s.V)
}

type T struct{ N int }

func pkgT() string {
	s := id(&struct{ V T }{T{4}})
	c := *s
	c.V.N++
	return fmt.Sprint(s.V.N, c.V.N)
}

func nest[T any](v T, mutate func(*T)) string {
	p := id(&struct {
		In struct{ V T }
		L  []T
	}{struct{ V T }{v}, []T{v}})
	c := *p
	mutate(&c.In.V)
	return fmt.Sprint(p.In.V, c.In.V, c.L)
}

type Box[T any] struct{ v T }

func (b Box[T]) Pair(mutate func(*T)) string {
	p := id(&struct{ V T }{b.v})
	c := id(*p)
	mutate(&c.V)
	return fmt.Sprint(p.V, c.V)
}

func (b Box[E]) Pair2() string {
	p := id(&struct{ V E }{b.v})
	return fmt.Sprint(p.V)
}

func set(x *[2]int) { x[0] = 9 }

func main() {
	fmt.Println(1, small(1))
	fmt.Println(arr([2]int{1, 2}, set))
	fmt.Println(arr2([2]int{1, 2}, set))
	fmt.Println(4, kv("k", 1.5), vk("k", 1.5), kv(1, "v"), vk(1, "v"))
	fmt.Println(5, rev("k", 2.5), rev2("k", 2.5), rev(2, "v"), rev2(2, "v"))
	fmt.Println(6, three(1, "b", 'c'), three2("a", 2.5), three("x", 2, [1]bool{true}))
	n := 7
	fmt.Println(7, ptr(&n), plain(8), plain("p"), plain([2]int{1, 2}))
	fmt.Println(8, pkgT())
	fmt.Println(9, nest([2]int{3, 4}, set), nest("s", func(s *string) { *s += "!" }))
	fmt.Println(10, Box[[2]int]{[2]int{5, 6}}.Pair(set), Box[string]{"e"}.Pair2(), Box[int]{3}.Pair(func(i *int) { *i = 30 }))
}
