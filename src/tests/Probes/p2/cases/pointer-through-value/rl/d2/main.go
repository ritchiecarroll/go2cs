package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func seq[E error](f func() (E, bool)) string { e, _ := f(); return e.Error() }

func main() {
	fmt.Println(seq(func() (*plain, bool) { return &plain{"a"}, true }))
}
