package main

import (
	"fmt"
)

type namer interface {
	Error() string
	Name() string
}
type plain struct{ s string }

func (p *plain) Name() string  { return "n" + p.s }
func (p *plain) Error() string { return "e" + p.s }

type other struct{ p *plain }

func (o other) Error() string { return "other" }
func (o other) As(target any) bool {
	t, ok := target.(**plain)
	if ok {
		*t = o.p
	}
	return ok
}

func attempt(f func()) {
	defer func() { fmt.Println("recovered:", recover()) }()
	f()
}

func set[E namer](p any, e E) string {
	q, ok := p.(*E)
	if !ok {
		return "no"
	}
	*q = e
	return e.Name()
}

func show[E namer](e E) string { return fmt.Sprintf("%T %v", e, e) + e.Name() }

func main() {
	var p *plain
	fmt.Println(set(&p, &plain{"a"}))
	fmt.Println(p != nil)
	fmt.Println(show(&plain{"a"}))
}
