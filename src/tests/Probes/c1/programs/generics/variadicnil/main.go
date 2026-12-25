package main

import "fmt"

type M func(p int, q ...int) int

type S struct{ M M }

func main() {
	var zero S
	s := S{M: func(p int, q ...int) int { return p + len(q) }}
	a := []any{s.M, zero.M}
	fmt.Println(len(a), a[0].(M)(1, 2), a[1].(M) == nil, a[1] == nil)
	var m M
	var x any = m
	fmt.Printf("%T %v\n", x, x == nil)
	fmt.Println(any(zero.M).(M) == nil)
}
