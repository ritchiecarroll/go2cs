package main

import "fmt"

func ga[K comparable, V any](k K, v V) []struct {
	K K
	V V
} {
	return []struct {
		K K
		V V
	}{{k, v}}
}

func gb[V any, K comparable](k K, v V) []struct {
	K K
	V V
} {
	r := make([]struct {
		K K
		V V
	}, 0, 2)
	r = append(r, struct {
		K K
		V V
	}{k, v})
	return append(r, ga(k, v)...)
}

type M[V any, K comparable] struct{ m map[K]V }

func (m M[V, K]) all() []struct {
	K K
	V V
} {
	var r []struct {
		K K
		V V
	}
	for k, v := range m.m {
		r = append(r, struct {
			K K
			V V
		}{k, v})
	}
	return r
}

func first[V any, K comparable](r []struct {
	K K
	V V
}) (V, K) { return r[0].V, r[0].K }

func main() {
	a, b := ga("a", 1), gb("b", 2.5)
	fmt.Println(a, b, a[0].K, b[1].V)
	fmt.Printf("%T %T\n", a, b)
	for _, e := range (M[[2]int, string]{map[string][2]int{"x": {1, 2}}}).all() {
		c := e
		c.V[0] = 9
		fmt.Println(e, c)
	}
	fmt.Println(first(a))
	fmt.Println(first(b))
	a = append(a, gb("c", 3)...)
	fmt.Println(a)
}
