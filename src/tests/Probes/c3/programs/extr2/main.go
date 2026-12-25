package main

import (
	"fmt"

	"extr2/base"
)

type param struct{ s string }

func (p *param) Build(s string) error { p.s = "m" + s; return nil }

func extract[T buildable[N], N any](label string) (T, error) {
	build := func(l string) (T, error) {
		var n T = new(N)
		err := n.Build(l)
		return n, err
	}
	return build(label)
}

func main() {
	a, err := extract[*base.Proxy]("a")
	b, _ := extract[*param]("b")
	fmt.Println(a.S, b.s, err)
}

type buildable[T any] interface {
	Build(s string) error
	*T
}
