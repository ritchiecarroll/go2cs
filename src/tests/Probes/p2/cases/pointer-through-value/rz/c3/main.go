package main

import "fmt"

type namer interface{ Name() string }
type plain struct{ s string }

func (p *plain) Name() string { return p.s }

type pair[E any] struct{ a, b E }

func in[E namer](v any, e E) string {
	_ = e.Name()
	switch v.(type) {
	case []E:
		return "slice"
	case pair[E]:
		return "pair"
	case func(E):
		return "func"
	}
	return "other"
}

func main() {
	p := &plain{"a"}
	fmt.Println(in([]*plain{p}, p), in(pair[*plain]{p, p}, p), in(func(*plain) {}, p))
}
