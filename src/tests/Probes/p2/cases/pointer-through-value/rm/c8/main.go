package main

import (
	"errors"
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](err error, h func(E) string) string {
	var e E
	if errors.As(err, &e) {
		return h(e)
	}
	return "no"
}

func main() {
	fmt.Println(outer(&plain{"a"}, func(p *plain) string { return p.s + p.Error() }))
}
