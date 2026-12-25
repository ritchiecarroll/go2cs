package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func text[E error](e E) string { return e.Error() }

func main() {
	f := text[*plain]
	fmt.Println(f(&plain{"a"}))
}
