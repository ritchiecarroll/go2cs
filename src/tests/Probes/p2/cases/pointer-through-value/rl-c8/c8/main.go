package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

type coded interface {
	error
	Code() int
}

func (p *plain) Code() int { return 7 }

func code[E coded](e E) string  { return fmt.Sprint(e.Code(), e.Error()) }
func outer[E coded](e E) string { return inner(e) }
func inner[E error](e E) string { return e.Error() }

func main() {
	fmt.Println(code(&plain{"a"}), outer(&plain{"b"}))
}
