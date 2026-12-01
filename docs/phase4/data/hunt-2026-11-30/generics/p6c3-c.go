package main

import "fmt"

type impl struct{ s string }

func (i *impl) Parse(s string) bool { i.s = s; return true }

type core[T any] interface{ *T }

type ptrCore[T any] interface {
	core[T]
	Parse(string) bool
}

func viaPtrCore[T any, P ptrCore[T]](s string) T {
	var t T
	P(&t).Parse(s)
	return t
}

func main() {
	fmt.Println(viaPtrCore[impl]("c").s)
}
