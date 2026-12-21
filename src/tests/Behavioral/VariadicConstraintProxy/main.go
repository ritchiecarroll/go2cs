package main

import (
	"fmt"

	"VariadicConstraintProxy/lib"
)

type item struct{ n string }

func (i *item) Name() string { return i.n }

// rename calls no method through T, so it binds the box and the caller's pointers come back as they went in.
func rename[T lib.Namer](xs ...T) []T { return xs }

func main() {
	x, y := &item{"x"}, &item{"y"}

	// A variadic ...T under a named constraint, called with listed pointer arguments and with a spread slice.
	fmt.Println(lib.Names(x, y))
	items := []*item{x, y}
	fmt.Println(lib.Names(items...))
	fmt.Println(lib.Names(items[1:]...))
	fmt.Println(lib.Tagged("m", x, y))
	fmt.Println(lib.Mix(x, items...), lib.Mix(y))

	// A nil spread passes nil, an empty spread passes an empty slice, and no arguments pass nil.
	var none []*item
	fmt.Println(lib.Names(none...), lib.IsNil(none...), lib.IsNil(items[:0]...), lib.IsNil[*item]())

	// The elided clause binds the box: an explicit instantiation with no arguments, one argument, and a spread.
	fmt.Println(lib.Count[*item](), lib.Count(x), lib.Count(items...))

	// The callee package's own calls, and a pointer to the callee package's type from here.
	fmt.Println(lib.Local())
	fmt.Println(lib.Names(&lib.Own{N: "o"}, &lib.Own{N: "p"}))

	got := rename(x, y)
	got[0].n = "changed"
	fmt.Println(x.n, len(got))

	// A spread slice binds as it is where T binds the box: the callee's slice is the caller's.
	shared := rename(items...)
	shared[1] = x
	fmt.Println(items[1].n, len(shared))
}
