package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](err error, h func(E) string) string {
	e, ok := err.(E)
	if !ok {
		return "no"
	}
	return h(e) + e.Error()
}

func main() {
	fmt.Println(outer(&plain{"a"}, func(p *plain) string { return p.s + p.Error() }))
}
