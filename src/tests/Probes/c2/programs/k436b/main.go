package main

import "fmt"

type pt int

func use[T any](x *struct{ V T }) T { return x.V }

func first[T ~int](v T) int {
	x := struct{ V T }{v}
	p := &struct {
		A []T
		B pt
	}{B: 2}
	_ = p
	return int(x.V) + int(use(&x))
}

func Hold[T any](v T) *struct{ V T } { return &struct{ V T }{v} }

func Vals[T any](v ...T) struct {
	A []T
	B pt
} {
	return struct {
		A []T
		B pt
	}{v, 1}
}

func Swap[A, B any](a A, b B) struct {
	X B
	Y A
} {
	return struct {
		X B
		Y A
	}{b, a}
}

func inner[B, A any](a A, b B) {
	fmt.Println(struct {
		X B
		Y A
	}{b, a})
}

type Gen[T any] struct {
	Rows []struct{ K T }
	in   struct{ H T }
}

func (g Gen[T]) In() struct{ H T } { return g.in }

func (g *Gen[T]) add(k T) { g.Rows = append(g.Rows, struct{ K T }{k}) }

func lateIface[T any](v any) bool { _, ok := v.(interface{ Get() T }); return ok }

func Iface[T any](v interface{ Get() T }) T { return v.Get() }

type num struct{}

func (num) Get() int { return 9 }

func main() {
	fmt.Println(first(1), Hold("s").V, Vals(1, 2), Swap(1, "b"))
	inner("a", 2)
	var g Gen[string]
	g.add("k")
	fmt.Println(g, g.In(), lateIface[int](num{}), Iface[int](num{}))
}
