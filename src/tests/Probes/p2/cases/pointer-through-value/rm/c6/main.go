package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

func outer[E error](e E) string { return inner(e) + e.Error() }
func inner[T any](t T) string   { return fmt.Sprint(t) }

func main() {
	fmt.Println(outer(&plain{"a"}))
}
