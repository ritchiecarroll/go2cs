package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func show[T namer](v T) {
	p := &v
	fmt.Printf("%T %v %v\n", p, p != nil, (*p).Name())
	var a any = p
	fmt.Println(a != nil)
}

func main() { show(&plain{"a"}) }
