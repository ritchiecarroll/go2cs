package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

type box[T namer] struct{ v T }

func (b box[T]) find(x any) (T, bool) {
	y, ok := x.(T)
	return y, ok
}

func kind[T namer](v T, x any) string {
	switch y := x.(type) {
	case T:
		return "T " + y.Name()
	case nil:
		return "nil"
	}
	return "other " + v.Name()
}

func main() {
	y, ok := box[*plain]{&plain{"a"}}.find(&plain{"b"})
	fmt.Println(y.Name(), ok)
	fmt.Println(kind(&plain{"a"}, &plain{"c"}), kind(&plain{"a"}, nil), kind(&plain{"a"}, 1))
}
