package main

import (
	"fmt"
	"slices"
)

func main() {
	s := []int{0, 1, 2, 3, 4}
	s = append(s[:1], s[2:]...)
	fmt.Println(s, len(s), cap(s))
	t := []int{0, 1, 2, 3, 4}
	t = append(t[:2], t[1:]...)
	fmt.Println(t)
	u := []int{1, 2, 3}
	u = append(u, u...)
	fmt.Println(u)
	v := []int{1, 2, 3, 4}
	v = slices.Delete(v, 1, 3)
	fmt.Println(v, len(v))
	w := []int{1, 2, 3}
	w = slices.Insert(w, 1, 10, 11)
	fmt.Println(w)
	x := []int{5, 6, 7, 8}
	x2 := x[:2]
	x2 = append(x2, x[3])
	fmt.Println(x, x2)
}
