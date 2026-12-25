package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func pick[T namer](v T, x any) string {
	if y, ok := x.(T); ok {
		return v.Name() + " found " + y.Name()
	}
	return v.Name() + " none"
}

func main() {
	fmt.Println(pick(&plain{"a"}, &plain{"b"}))
	fmt.Println(pick(&plain{"a"}, 3))
}
