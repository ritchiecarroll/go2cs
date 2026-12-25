package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func same[E error](e E) E     { _ = e.Error(); return e }
func zero[E error](e E) (z E) { _ = e.Error(); return }

func main() {
	p := &plain{"a"}
	q := same(p)
	q.s = "b"
	fmt.Println(p.s, q == p, zero(p) == nil, same(p).s)
}
