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

func all[E namer](vs []any) (s string) {
	for _, v := range vs {
		if e, ok := v.(E); ok {
			s += e.Name()
		} else {
			s += "."
		}
	}
	return
}

func store[E namer](v any) (n int, s string) {
	m := map[any]string{}
	e := v.(E)
	m[e] = e.Name()
	c := make(chan E, 1)
	c <- e
	return len(m), m[v] + (<-c).Error()
}

func main() {
	fmt.Println(all[*plain]([]any{&plain{"a"}, 1, &plain{"b"}, nil, other{}}))
	fmt.Println(store[*plain](&plain{"a"}))
}
