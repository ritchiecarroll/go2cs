package main

import (
	"fmt"
	"sort"
)

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func order[T namer](a, b T) string {
	vs := []T{a, b}
	sort.Slice(vs, func(i, j int) bool { return vs[i].Name() < vs[j].Name() })
	x := any(vs[0])
	_, ok := x.(*plain)
	return fmt.Sprint(vs[0].Name(), vs[1].Name(), ok)
}

func main() { fmt.Println(order(&plain{"b"}, &plain{"a"})) }
