package main

import (
	"fmt"
	"sort"
)

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func list[T namer](v T) []T { fmt.Println(v.Name()); return []T{v} }

type myErr struct{ s string }

func (e *myErr) Error() string { return e.s }

func text[E error](err E) string { return err.Error() }

func main() {
	ps := list(&plain{"a"})
	sort.Slice(ps, func(i, j int) bool { return false })
	x, ok := any(ps).([]*plain)
	fmt.Println(len(x), ok, text[error](&myErr{"e"}))
}
