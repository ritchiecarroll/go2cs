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

func pick[E namer](v any) (E, bool) { e, ok := v.(E); return e, ok }

func same[E namer](v any, w E) string {
	e, ok := v.(E)
	if !ok {
		return "no"
	}
	f, ok2 := pick[E](v)
	return fmt.Sprint(any(e) == v, any(e) == any(w), ok2, any(f) == any(e), e.Name())
}

func main() {
	p := &plain{"a"}
	fmt.Println(same(p, p), same(&plain{"a"}, p), same(3, p))
	q, ok := pick[*plain](p)
	fmt.Println(q == p, ok)
}
