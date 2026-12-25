package main

import "fmt"

type F func(string, ...int)

func (f F) N() bool { return f == nil }

type I interface{ N() bool }

type W struct{ f F }

func main() {
	var f F
	var a any = f
	fmt.Println(a.(I).N())
	w := W{}
	a = w.f
	fmt.Printf("%T\n", a)
	s := []any{f, w.f, F(nil)}
	fmt.Println(len(s), s[2].(F) == nil)
}
