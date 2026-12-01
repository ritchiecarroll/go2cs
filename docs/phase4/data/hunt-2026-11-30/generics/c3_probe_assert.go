package main

import "fmt"

type Setter[T any] interface {
	Set(string)
}

type A struct{ s string }

func (a *A) Set(v string) { a.s = "A:" + v }

func One[T any](v string) T {
	var t T
	p := any(&t).(Setter[T])
	p.Set(v)
	return t
}

func main() {
	fmt.Println(One[A]("q"))
}
