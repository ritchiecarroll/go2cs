package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

func as[E namer](v any) (E, bool) { e, ok := v.(E); return e, ok }

func pick[E namer](v any) string {
	e, ok := as[E](v)
	if !ok {
		return "no"
	}
	return e.Name()
}

func main() { fmt.Println(pick[*plain](&plain{"a"}), pick[*plain](3)) }
