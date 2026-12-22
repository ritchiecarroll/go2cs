// Another package's generic type whose methods call an unexported method of its type argument, which this package's types
// have by embedding.
package main

import (
	"fmt"

	"GenericConstraintProxy/lib"
)

type holding struct {
	lib.Holder[*own]
	n int
}

type boxed[E any] struct {
	*lib.Base
	item E
}

type value struct{ *lib.Base }

func holders() {
	b := lib.Holder[*lib.Base]{V: two()}
	o := &own{name: "o"}
	h := lib.Holder[*own]{V: o}
	// The library's own type and this package's, called in both orders.
	fmt.Println(b.Bump(), h.Bump(), b.Bump(), o.Sum, lib.Own())

	mark := h.Mark()
	mark("kept")
	fmt.Println(o.Sum, b.V.Sum)

	// The function that makes a Holder returns the type this package names.
	var made *lib.Holder[*own] = lib.NewHolder(o)
	var kept any = made
	_, same := kept.(*lib.Holder[*own])
	fmt.Println(made.Twice(), same)

	e := &holding{Holder: h, n: 1}
	fmt.Println(e.Bump(), e.Twice(), o.Sum)

	fmt.Println(lib.NewHolder(value{two()}).Twice(), lib.Holder[*value]{V: &value{two()}}.Bump())
	fmt.Println(lib.NewHolder(&boxed[string]{Base: two()}).Twice(), lib.NewHolder(boxed[int]{Base: two()}).Bump())
	fmt.Println(lib.Holder[lib.Marked]{V: o}.Bump(), o.Sum)
	fmt.Println(lib.Deck[int, *own]{S: o}.Seal(100))

	defer func() { fmt.Println(recover()) }()
	var none *own
	lib.NewHolder(none).Bump()
}
