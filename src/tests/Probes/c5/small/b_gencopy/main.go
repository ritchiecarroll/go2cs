package main

import "fmt"

func set[T any](p *T, v T)        { *p = v }
func swap[T any](a []T, i, j int) { a[i], a[j] = a[j], a[i] }
func main() {
	a, b := [2]int{1, 2}, [2]int{3, 4}
	q := &a
	set(q, b)
	b[0] = 9
	fmt.Println(a, *q)
	s := [][2]int{{1, 1}, {2, 2}}
	p := &s[0]
	swap(s, 0, 1)
	fmt.Println(*p, s)
}
