package main

import "fmt"

// A PT parameter of the idiom crossing into an interface carries the POINTER, as any *T does: into a []any element,
// an explicit any(p), fmt's ...any, a two-any call and a deferred call. The interface holds *T, so %T reads *main.Cell,
// a nil PT is a typed nil (not Go's nil interface), and a write through the []any element, asserted back to PT,
// reaches the caller's T.

type Cell struct{ n int }

func (c *Cell) Set(n int) { c.n = n }

type IntSetter[T any] interface {
	*T
	Set(int)
}

func kinds(a, b any) string { return fmt.Sprintf("%T %v %T", a, a == nil, b) }

func IntoInterfaces[T any, PT IntSetter[T]](label string, p PT) {
	defer fmt.Println(label, "deferred", kinds(p, 0))
	if p != nil {
		p.Set(1)
	}
	xs := []any{p, 0}
	fmt.Println(label, "slice", kinds(xs[0], xs[1]))
	fmt.Println(label, "explicit", kinds(any(p), 0))
	fmt.Printf("%s variadic %T\n", label, p)
	fmt.Println(label, "two", kinds(p, 0))
	if s, ok := xs[0].(PT); ok && s != nil {
		s.Set(7)
	}
}

func ifaces() {
	var c Cell
	IntoInterfaces[Cell]("set", &c)
	fmt.Println("written through the interface:", c.n)
	IntoInterfaces[Cell]("nil", nil)
}
