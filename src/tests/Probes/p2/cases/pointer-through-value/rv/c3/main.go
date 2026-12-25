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

func kind[E namer](v any) string {
	switch e := v.(type) {
	case nil:
		return "nil"
	case E:
		return "E " + e.Name()
	case error:
		return "error " + e.Error()
	}
	return "other"
}

func main() {
	var none *plain
	fmt.Println(kind[*plain](&plain{"a"}), kind[*plain](nil), kind[*plain](other{}), kind[*plain](3))
	attempt(func() { kind[*plain](none) })
	var n namer = &plain{"b"}
	fmt.Println(kind[*plain](n), kind[namer](n))
}
