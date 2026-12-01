package main

import "fmt"

type Key struct {
	A int
	B string
}

func Index[T comparable](xs []T, x T) int {
	for i, v := range xs {
		if v == x {
			return i
		}
	}
	return -1
}

func Count[K comparable](xs []K) map[K]int {
	m := map[K]int{}
	for _, x := range xs {
		m[x]++
	}
	return m
}

func Eq[T comparable](a, b T) bool { return a == b }

func main() {
	ks := []Key{{1, "a"}, {2, "b"}, {1, "a"}}
	fmt.Println(Index(ks, Key{2, "b"}), Index(ks, Key{3, "c"}))
	m := Count(ks)
	fmt.Println(m[Key{1, "a"}], m[Key{2, "b"}], len(m))
	fmt.Println(Eq[any](1, 1), Eq[any](1, int64(1)), Eq[any](nil, nil))
	fmt.Println(Eq([2]int{1, 2}, [2]int{1, 2}), Eq(&ks[0], &ks[0]), Eq(&ks[0], &ks[2]))
	var e1, e2 error
	fmt.Println(Eq(e1, e2))
	fmt.Println(Eq(0.0, -0.0))
}
