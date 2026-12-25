package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](e *E) string { return (*e).Error() }

func main() {
	p := &plain{"a"}
	fmt.Println(outer(&p))
}
