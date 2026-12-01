package main

import "fmt"

type S struct{ A [2]int }

func id[T any](x T) T { return x }
func mutate[T any](x T, f func(*T)) { f(&x) }

func main() {
	s := S{[2]int{1, 2}}
	t := id(s)
	t.A[0] = 9
	fmt.Println(s, t)
	mutate(s, func(p *S) { p.A[1] = 8 })
	fmt.Println(s)
	a := [2]int{1, 2}
	mutate(a, func(p *[2]int) { p[0] = 7 })
	fmt.Println(a)
}
