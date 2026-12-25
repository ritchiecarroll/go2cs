package main

import "fmt"

type fn func() int

func (f fn) Len() int {
	if f == nil {
		return -1
	}
	return f()
}

type lener interface{ Len() int }

type holder struct{ f func() }

func cmp(name string, x, y any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, x == y)
}

func cmpL(name string, x, y lener) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, x == y)
}

func main() {
	var none fn
	seven := fn(func() int { return 7 })

	// The shell tier: asserted from any to an interface literal.
	var a, b any = none, seven
	v, _ := a.(interface{ Len() int })
	w, _ := a.(interface{ Len() int })
	s, _ := b.(interface{ Len() int })
	t, _ := b.(interface{ Len() int })
	cmpL("shell nil==nil", v, w)
	cmpL("shell seven==seven", s, t)
	cmpL("shell nil==seven", v, s)

	// Direct conversion to a named interface.
	var x, y lener = none, none
	var z lener = seven
	cmpL("lener nil==nil", x, y)
	cmpL("lener nil==seven", x, z)
	cmpL("lener nil==untyped nil", x, nil)

	// any holding a named func type.
	cmp("any nil==nil", any(none), any(none))
	cmp("any seven==seven", any(seven), any(seven))
	cmp("any nil==seven", any(none), any(seven))
	cmp("any nil==untyped nil", any(none), nil)
	cmp("any nil fn==int", any(none), any(1))

	// any holding an unnamed func type.
	var f func()
	cmp("any func() nil==nil", any(f), any(f))
	g := func() {}
	cmp("any func() g==g", any(g), any(g))

	// A struct with a func field.
	cmp("any holder==holder", any(holder{}), any(holder{}))
	cmp("any holder==int", any(holder{}), any(1))
}
