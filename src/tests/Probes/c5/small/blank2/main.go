package main

import "fmt"

type T struct{ a int }

func (t *T) M() int { return t.a }

type (
	_ T
	_ struct{ T }
	_ int
	_ interface{ M() int }
	_ func(int) string
	_ = T
	_ map[string]T
)

type _[P any] struct{ p P }

func main() {
	type _ int
	type _ struct{ x int }
	fmt.Println((&T{3}).M())
}
