package main

import "fmt"

// A generic struct that embeds a generic struct that embeds an interface: Go promotes the interface's methods through
// both levels.

type Getter[T any] interface {
	lock() T
	event(v T)
}

type Namer interface{ checked() string }

type cell[T any] struct{ v T }

func (c *cell[T]) lock() T   { return c.v }
func (c *cell[T]) event(v T) { c.v = v }

type tag struct{ s string }

func (t tag) checked() string { return "tag " + t.s }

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

func (p partial[T]) lock() T { var z T; return z }

func use[T any](g Getter[T], v T) T { g.event(v); return g.lock() }

func inside[T any](v T) (T, string) {
	o := outer[T]{middle: middle[T]{base: base[T]{Getter: &cell[T]{}, Namer: tag{"in"}}}}
	var g Getter[T] = o
	g.event(v)
	var n Namer = &o
	return o.lock(), n.checked()
}

func main() {
	m := middle[int]{base: base[int]{Getter: &cell[int]{1}, Namer: tag{"m"}}}
	o := outer[int]{middle: m}
	fmt.Println(m.lock(), o.lock(), m.checked(), o.checked())
	o.event(5)
	fmt.Println(m.lock(), o.lock(), use[int](o, 6), use[int](&o, 7), m.lock())
	p := pointers[int]{&m}
	p.event(8)
	fmt.Println(p.lock(), use[int](p, 9), o.lock(), p.checked())
	s := swapped[string, int]{m}
	fmt.Println(use[int](s, 10), s.checked())
	f := fixed{middle[string]{base: base[string]{Getter: &cell[string]{"a"}, Namer: tag{"f"}}}}
	fmt.Println(use[string](f, "b"), f.checked(), Getter[string](f).lock())
	q := partial[int]{m}
	fmt.Println(use[int](q, 11), m.lock(), q.checked())
	fmt.Println(inside("x"))
	fmt.Println(inside(2.5))
	get := o.lock
	set := outer[int].event
	set(o, 12)
	fmt.Println(get(), outer[int].checked(o))
	_, isGetter := any(o).(Getter[int])
	_, isOther := any(o).(Getter[string])
	_, isNamer := any(o).(Namer)
	fmt.Println(isGetter, isOther, isNamer)
	defer func() { fmt.Println("recovered:", recover() != nil) }()
	var zero outer[int]
	zero.lock()
}
