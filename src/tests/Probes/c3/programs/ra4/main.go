package main

import "fmt"

// one struct, one use, no comma-ok: which field types stop an assertion between two functions
func a() any { return struct{ P []struct{ N int } }{[]struct{ N int }{{1}}} }
func b() any { return struct{ V interface{ Foo() } }{} }

type foo struct{}

func (foo) Foo() {}
func c() any     { return struct{ V interface{ Foo() } }{foo{}} }

func main() {
	v, ok := b().(struct{ V interface{ Foo() } })
	fmt.Println(v.V == nil, ok)
	v, ok = c().(struct{ V interface{ Foo() } })
	fmt.Println(v.V != nil, ok)
	w, ok := a().(struct{ P []struct{ N int } })
	fmt.Println(len(w.P), ok)
}
