package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func ptr[T namer](v T, x any) string {
	if p, ok := x.(*T); ok {
		*p = v
		return "set " + (*p).Name()
	}
	return "none"
}

func main() {
	p := &plain{"x"}
	fmt.Println(ptr(&plain{"a"}, &p), p.s)
}
