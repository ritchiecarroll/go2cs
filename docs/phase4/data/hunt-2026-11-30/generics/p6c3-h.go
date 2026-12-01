package main

import "fmt"

type impl struct{ s string }

func (i *impl) Parse(s string) bool { i.s = s; return true }

type ptrCore[T any] interface {
	*T
	Parse(string) bool
}

func viaPtrCore[T any, P ptrCore[T]](s string) T {
	var t T
	P(&t).Parse(s)
	return t
}

func outer[T any, P ptrCore[T]](s string) T { return viaPtrCore[T, P](s) }

type Box[T any, P ptrCore[T]] struct{ v T }

func (b *Box[T, P]) Set(s string) { P(&b.v).Parse(s) }

func main() {
	f := viaPtrCore[impl]
	fmt.Println(f("c").s, outer[impl]("d").s)
	var b Box[impl, *impl]
	b.Set("e")
	fmt.Println(b.v.s)
}
