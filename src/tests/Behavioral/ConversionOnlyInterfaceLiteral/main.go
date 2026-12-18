package main

import "fmt"

// An anonymous interface literal written ONLY as a conversion's target is lifted to a named type,
// as one written at a declaration is (AnonInterfaceConversion). The conversion's result is read
// through a selector and through a type assertion, so the cast is parenthesized before either.

type v struct{ n int }

func (x v) String() string { return fmt.Sprint("v", x.n) }
func (x v) Foo() int       { return x.n + 1 }

func main() {
	fmt.Println(interface{ String() string }(v{1}).String())

	s, ok := interface{ String() string }(v{2}).(fmt.Stringer)
	fmt.Println(s, ok)

	// A literal another site also writes keeps that site's lift.
	c := interface{ Foo() int }(v{3})
	var d interface{ Foo() int } = v{3}
	fmt.Println(c.Foo(), d.Foo())
}
