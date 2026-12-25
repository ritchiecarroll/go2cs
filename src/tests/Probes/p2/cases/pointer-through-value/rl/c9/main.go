package main

import (
	"fmt"
)

type plain struct{ s string }

func (p *plain) Error() string { return p.s }

type gen[T any] struct{ v T }

func (g *gen[T]) Error() string { return fmt.Sprint(g.v) }

func text[E error](e E) string { return e.Error() }
func mk[T any](v T) string     { return text(&gen[T]{v}) }

func main() {
	fmt.Println(text(&gen[int]{3}), mk("s"))
}
