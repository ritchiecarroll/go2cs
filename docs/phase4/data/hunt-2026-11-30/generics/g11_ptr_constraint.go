package main

import "fmt"

type Setter[T any] interface {
	*T
	Set(string)
}

type A struct{ s string }

func (a *A) Set(v string) { a.s = "A:" + v }

type B struct{ n int }

func (b *B) Set(v string) { b.n = len(v) }

func Make[T any, PT Setter[T]](vs ...string) []T {
	out := make([]T, len(vs))
	for i, v := range vs {
		PT(&out[i]).Set(v)
	}
	return out
}

func One[T any, PT Setter[T]](v string) T {
	var t T
	p := PT(&t)
	p.Set(v)
	return t
}

func main() {
	fmt.Println(Make[A]("x", "yy"))
	fmt.Println(Make[B]("x", "yyy"))
	fmt.Println(One[A]("q"), One[B]("abcd"))
}
