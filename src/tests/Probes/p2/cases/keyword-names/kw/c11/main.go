package main

import "fmt"

// An anonymous interface literal written ONLY as a conversion's target is lifted to a named type,
// as one written at a declaration is (AnonInterfaceConversion). The conversion's result is read
// through a selector and through a type assertion, so the cast is parenthesized before either.

type v struct{ n int }

func (x v) String() string { return fmt.Sprint("v", x.n) }
func (x v) lock() int      { return x.n + 1 }

type p struct{ n int }

func (x *p) String() string { return fmt.Sprint("p", x.n) }

func main() {
	fmt.Println(interface{ String() string }(v{1}).String())

	s, ok := interface{ String() string }(v{2}).(fmt.Stringer)
	fmt.Println(s, ok)

	// A literal another site also writes keeps that site's lift.
	c := interface{ lock() int }(v{3})
	var d interface{ lock() int } = v{3}
	fmt.Println(c.lock(), d.lock())

	// A type switch is a postfix on the conversion as well: the non-empty literal's cast is wrapped before `.(type)`.
	switch t := interface{ String() string }(&p{5}).(type) {
	case v:
		fmt.Println("v", t.n)
	case *p:
		fmt.Println("*p", t.n)
	}

	besideDefined(total{4, 5})
}

// A literal spelled as a defined type's own is lifted too: the definition declares adder and lifts nothing.
type adder interface{ event() int }

type total struct{ a, b int }

func (t total) event() int { return t.a + t.b }

func besideDefined(t total) {
	var a adder = t
	fmt.Println(a.event(), interface{ event() int }(t).event())

	switch y := interface{ event() int }(a).(type) {
	case total:
		fmt.Println("total", y.b)
	}
}
