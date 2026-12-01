package main

import "fmt"

type impl struct{ s string }

func (i *impl) Parse(s string) bool { i.s = s; return true }

func viaInline[T any, P interface {
	*T
	Parse(string) bool
}](s string) T {
	var t T
	P(&t).Parse(s)
	return t
}

func main() {
	fmt.Println(viaInline[impl]("c").s)
}
