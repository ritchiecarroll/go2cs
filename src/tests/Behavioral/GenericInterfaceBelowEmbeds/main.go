package main

import "fmt"

// A generic struct that embeds a generic struct that embeds an interface: Go promotes the interface's methods through
// both levels.

type Getter[T any] interface {
	Get() T
	Set(v T)
}

type Namer interface{ Name() string }

type cell[T any] struct{ v T }

func (c *cell[T]) Get() T  { return c.v }
func (c *cell[T]) Set(v T) { c.v = v }

type tag struct{ s string }

func (t tag) Name() string { return "tag " + t.s }

type base[T any] struct {
	n int
	Getter[T]
	Namer
}

type middle[T any] struct {
	pad int
	base[T]
}

type outer[T any] struct {
	pad2 string
	middle[T]
}

type pointers[T any] struct{ *middle[T] }

type swapped[K comparable, V any] struct{ middle[V] }

type fixed struct{ middle[string] }

type partial[T any] struct{ middle[T] }

func (p partial[T]) Get() T { var z T; return z }

func use[T any](g Getter[T], v T) T { g.Set(v); return g.Get() }

func inside[T any](v T) (T, string) {
	o := outer[T]{middle: middle[T]{base: base[T]{Getter: &cell[T]{}, Namer: tag{"in"}}}}
	var g Getter[T] = o
	g.Set(v)
	var n Namer = &o
	return o.Get(), n.Name()
}

func main() {
	m := middle[int]{base: base[int]{Getter: &cell[int]{1}, Namer: tag{"m"}}}
	o := outer[int]{middle: m}
	fmt.Println(m.Get(), o.Get(), m.Name(), o.Name())
	o.Set(5)
	fmt.Println(m.Get(), o.Get(), use[int](o, 6), use[int](&o, 7), m.Get())
	p := pointers[int]{&m}
	p.Set(8)
	fmt.Println(p.Get(), use[int](p, 9), o.Get(), p.Name())
	s := swapped[string, int]{m}
	fmt.Println(use[int](s, 10), s.Name())
	f := fixed{middle[string]{base: base[string]{Getter: &cell[string]{"a"}, Namer: tag{"f"}}}}
	fmt.Println(use[string](f, "b"), f.Name(), Getter[string](f).Get())
	q := partial[int]{m}
	fmt.Println(use[int](q, 11), m.Get(), q.Name())
	fmt.Println(inside("x"))
	fmt.Println(inside(2.5))
	get := o.Get
	set := outer[int].Set
	set(o, 12)
	fmt.Println(get(), outer[int].Name(o))
	_, isGetter := any(o).(Getter[int])
	_, isOther := any(o).(Getter[string])
	_, isNamer := any(o).(Namer)
	fmt.Println(isGetter, isOther, isNamer)
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	var zero outer[int]
	zero.Get()
}
