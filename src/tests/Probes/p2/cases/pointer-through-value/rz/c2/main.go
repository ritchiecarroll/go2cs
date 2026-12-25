package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func out[E namer](e E) any { _ = e.Name(); return []E{e} }
func fn[E namer](e E) any  { _ = e.Name(); return func() E { return e } }

func main() {
	x, ok := out(&plain{"a"}).([]*plain)
	fmt.Println(len(x), ok)
	g, ok := fn(&plain{"a"}).(func() *plain)
	fmt.Println(g != nil, ok)
}
