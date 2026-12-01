package main

import "fmt"

func Fill[T any](v T) [3]T {
	var a [3]T
	for i := range a {
		a[i] = v
	}
	return a
}

func Eq[T comparable](a, b [2]T) bool { return a == b }

type Grid[T any] [2][2]T

func (g Grid[T]) Flip() Grid[T] {
	var r Grid[T]
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			r[j][i] = g[i][j]
		}
	}
	return r
}

func main() {
	fmt.Println(Fill(7), Fill("x"), Fill[*int](nil))
	fmt.Println(Eq([2]string{"a", "b"}, [2]string{"a", "b"}), Eq([2]int{1, 2}, [2]int{2, 1}))
	g := Grid[int]{{1, 2}, {3, 4}}
	fmt.Println(g, g.Flip(), len(g))
	a := Fill(1)
	b := a
	b[0] = 9
	fmt.Println(a, b)
	fmt.Printf("%T %v\n", Fill(1.5), Fill(1.5))
}
