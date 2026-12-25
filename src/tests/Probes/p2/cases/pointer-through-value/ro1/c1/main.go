package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](e E) string { return show(e) }
func show(e error) string       { return e.Error() }

func main() {
	fmt.Println(outer(&plain{"a"}))
}
