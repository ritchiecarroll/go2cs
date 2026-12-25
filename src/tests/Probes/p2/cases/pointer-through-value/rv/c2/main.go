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

func must[E namer](v any) string { return v.(E).Name() }

func main() {
	fmt.Println(must[*plain](&plain{"a"}))
	attempt(func() { must[*plain](3) })
	attempt(func() { must[*plain](nil) })
	attempt(func() { fmt.Println(must[*plain](other{})) })
}
