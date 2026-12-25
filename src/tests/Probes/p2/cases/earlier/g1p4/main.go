package main

import "fmt"

func toAny[T any](x T) any { return any(x) }

func toAny2[T any](x T) (any, T) { y := any(x); return y, x }

func local[T any](s []T) any { v := s[0]; return any(v) }

func main() {
	a := [2]int{1, 2}
	x := toAny(a)
	y, z := toAny2(a)
	l := local([][2]int{a})
	a[0] = 9
	fmt.Println(x, y, z, l)
}
