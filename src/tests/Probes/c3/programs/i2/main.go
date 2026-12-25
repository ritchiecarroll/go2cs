package main

import "fmt"

type T struct {
	a int
	_ int
	b int
}
type U struct {
	a int
	_ [2]int
	_ string
}
type G[E any] struct {
	_ E
	v int
}
type O struct {
	t T
	n int
}

func main() {
	x := T{1, 7, 2}
	y := T{1, 8, 2}
	z := T{a: 1, b: 2}
	fmt.Println("01", x == y, x != y, x == z)
	fmt.Println("02", any(x) == any(y))
	fmt.Println("03", len(map[T]int{x: 1, z: 2}))
	m := map[T]int{}
	m[x], m[y] = 1, 2
	fmt.Println("04", len(m), m[z])
	fmt.Println("05", U{1, [2]int{1, 2}, "a"} == U{1, [2]int{3, 4}, "b"})
	fmt.Println("06", G[int]{1, 2} == G[int]{3, 2})
	fmt.Println("07", O{x, 1} == O{y, 1}, [1]T{x} == [1]T{y})
	ch := make(chan T, 1)
	ch <- x
	fmt.Println("08", <-ch == y)
	switch any(x) {
	case any(y):
		fmt.Println("09 match")
	default:
		fmt.Println("09 none")
	}
	l := struct {
		_ int
		k int
	}{1, 2}
	r := struct {
		_ int
		k int
	}{5, 2}
	fmt.Println("10", l == r)
	fmt.Println("11", x, z)
}
