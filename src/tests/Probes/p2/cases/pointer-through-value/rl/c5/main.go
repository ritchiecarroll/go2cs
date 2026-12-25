package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func each[E error](es map[string]E, f func(E) string) (s string) {
	for _, e := range es {
		s += e.Error() + f(e)
	}
	return
}

func main() {
	fmt.Println(each(map[string]*plain{"k": {"a"}}, func(p *plain) string { return p.s + "!" }))
}
