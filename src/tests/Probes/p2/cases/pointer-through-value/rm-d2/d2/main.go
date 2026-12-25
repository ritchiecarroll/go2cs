package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E interface{ error }](e E) string { return e.Error() }
func two[E interface {
	error
	comparable
}](a, b E) string {
	return fmt.Sprint(a == b, a.Error())
}

func main() {
	p := &plain{"a"}
	fmt.Println(outer(p), two(p, p))
}
