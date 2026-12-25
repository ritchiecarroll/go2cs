package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func list[T namer](v T) any { fmt.Println(v.Name()); return []T{v} }

func main() {
	ps, ok := list(&plain{"a"}).([]*plain)
	fmt.Println(len(ps), ok)
}
