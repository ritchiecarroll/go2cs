package main

import (
	"fmt"
	"lk1/lib"
)

type Named interface{ Name() string }

type cat struct{}

func (cat) Name() string { return "cat" }

func twice[T Named](t T) string { return lib.Show(t) + lib.Show(t) }

type Both interface {
	Named
	fmt.Stringer
}

func (cat) String() string { return "s" }

func both[T Both](t T) string { return lib.Show(t) }

func main() {
	fmt.Println(twice(cat{}))
	fmt.Println(both(cat{}))
}
