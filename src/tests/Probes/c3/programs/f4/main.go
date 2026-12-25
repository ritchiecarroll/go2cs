package main

import (
	"fmt"
	"slices"
)

func Swap[T any](a, b *T) { *a, *b = *b, *a }

func main() {
	a, b := [2]int{1, 2}, [2]int{3, 4}
	s := a[:]
	Swap(&a, &b)
	fmt.Println(a, b, s)
	rows := [][2]int{{1, 2}, {3, 4}}
	r0 := rows[0][:]
	slices.Reverse(rows)
	r0[0] = 9
	fmt.Println(rows, r0)
}
