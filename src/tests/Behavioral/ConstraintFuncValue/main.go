package main

import (
	"fmt"

	"ConstraintFuncValue/lib"
)

type item struct{ n string }

func (i *item) Name() string { return i.n }

// own is a same-package generic function under the foreign constraint.
func own[T lib.Namer](x T) string { return "own:" + x.Name() }

func apply(f func(*item) string, x *item) string { return f(x) }

func main() {
	x, y := &item{"x"}, &item{"y"}
	items := []*item{x, y}

	// Explicit instantiations used as values.
	one := lib.One[*item]
	pick := lib.Pick[*item]
	names := lib.Names[*item]
	mix := lib.Mix[*item]
	walk := lib.Walk[*item]
	mk := lib.Make[*item]
	fmt.Println(one(x), pick(y, x).n, names(x, y), mix(x, y), walk(items), mk(func() *item { return y }))

	// Spread, empty and nil through the variadic value.
	var none []*item
	fmt.Printf("%q %q %q %q\n", names(items...), names(), names(none...), mix(y))

	// Inferred instantiations: a typed variable and an argument.
	var inferred func(*item) string = lib.One
	var variadic func(...*item) string = lib.Names
	fmt.Println(inferred(y), variadic(y, x), apply(lib.One, x), apply(own, y), apply(own[*item], x))

	// The direct calls, for comparison.
	fmt.Println(lib.One(x), lib.Pick(y, x).n, lib.Names(x, y), lib.Mix(x, y), lib.Walk(items), lib.Make(func() *item { return y }))
}
