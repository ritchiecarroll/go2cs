package main

import "fmt"

type A struct{ s string }

func (a *A) Set(v string) { a.s = "A:" + v }

func One[T any, PT interface {
	*T
	Set(string)
}](v string) T {
	var t T
	p := PT(&t)
	p.Set(v)
	return t
}

func main() {
	fmt.Println(One[A]("q"))
}
