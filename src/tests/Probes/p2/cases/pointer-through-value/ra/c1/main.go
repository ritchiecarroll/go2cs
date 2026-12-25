package main

import (
	"fmt"
	"sort"
)

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func list[T namer](v T) any { fmt.Println(v.Name()); return []T{v} }

func main() {
	ps, ok := list[namer](&plain{"a"}).([]namer)
	fmt.Println(len(ps), ok, any(ps) != nil)
	es := []int{2, 1}
	sort.Ints(es)
	fmt.Println(es)
}
