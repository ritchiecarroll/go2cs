package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func must[T namer](v T, x any) string {
	defer func() { fmt.Println(recover() != nil) }()
	return v.Name() + x.(T).Name()
}

func main() {
	fmt.Println(must(&plain{"a"}, &plain{"b"}))
	fmt.Println(must(&plain{"a"}, 4))
}
