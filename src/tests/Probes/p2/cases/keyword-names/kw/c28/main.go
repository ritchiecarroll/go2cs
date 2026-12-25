package main

import "fmt"

// An interface written in place over a type parameter, as a struct field or a parameter, is one Go type for each
// instantiation of its declaration. Values convert to it above its declaration, inside generic code and at closed
// arguments, by value and by pointer.

func main() {
	fields()
	parameters()
	between()
	back()
	pairs()
	inferred()
}

func fields() {
	h := (&counter[int]{5}).hold()
	fmt.Println(h.src.lock())
	(&counter[int]{6}).put(&h)
	fmt.Println(h.src.lock())
	h.src = &counter[int]{7}
	fmt.Println(h.src.lock())
	k := held[int]{src: &ints{8}}
	fmt.Println(k.src.lock())
	k = held[int]{&ints{9}}
	fmt.Println(k.src.lock(), wrap("w").src.lock(), wrap(2.5).src.lock())
	var none held[string]
	fmt.Println(none.src == nil, k.src == nil)
	k.src.(*ints).n = 10
	fmt.Println(k.src.lock())
	_, isValue := wrap("w").src.(value[string])
	_, isCounter := wrap("w").src.(*counter[string])
	fmt.Println(isValue, isCounter)
}

func parameters() {
	fmt.Println(read[int](&ints{11}), read[string](&counter[string]{"p"}), read[string](value[string]{"q"}))
	fmt.Println(readAll[int]([]int{1, 2}, &ints{12}))
}

// One slot's value converts to another slot, and to a declared generic interface.
func between() {
	h := held[int]{src: &ints{13}}
	fmt.Println(read[int](h.src))
	var g getter[int] = h.src
	fmt.Println(g.lock())
	h.src = g
	fmt.Println(h.src.lock(), h.src == g)
	var a any = h.src
	fmt.Println(a.(getter[int]).lock())
	o := held[int]{src: h.src}
	fmt.Println(o.src == h.src)
	q := made()
	h.src = q
	fmt.Println(h.src.lock(), h.src == q, read[int](q))
}

// made's result is the same Go type as held[int]'s field, written with no type parameter.
func made() interface{ lock() int } { return &ints{14} }

// The generic field's value moves back into slots of the closed shape, and of another generic declaration's.
func back() {
	h := held[int]{src: &ints{15}}
	var q interface{ lock() int } = h.src
	b := box{src: h.src}
	fmt.Println(q.lock(), b.src.lock(), q == h.src, take(h.src), again(h).lock())
	list := []interface{ lock() int }{h.src, q}
	named := map[string]interface{ lock() int }{"a": h.src}
	fmt.Println(list[0] == list[1], named["a"].lock())
	several := []held[int]{{src: q}, {q}, {&ints{16}}}
	fmt.Println(several[0].src.lock(), several[1].src == q, several[2].src.lock())
}

type box struct{ src interface{ lock() int } }

func take(x interface{ lock() int }) int { return x.lock() }

func again[T any](h held[T]) interface{ lock() T } { return h.src }

func pairs() {
	p := pair[string, int]{conv: table{"a": 1, "b": 2}}
	v, ok := p.conv.event("b")
	fmt.Println(v, ok)
	v, ok = p.conv.event("c")
	fmt.Println(v, ok)
	q := swap(p)
	fmt.Println(q.conv.event(1))
}

type counter[T any] struct{ v T }

func (c *counter[T]) lock() T { return c.v }

func (c *counter[T]) hold() held[T]  { return held[T]{src: c} }
func (c *counter[T]) put(h *held[T]) { h.src = c }

type value[T any] struct{ v T }

func (g value[T]) lock() T { return g.v }

func wrap[U any](u U) held[U] { return held[U]{src: value[U]{u}} }

type ints struct{ n int }

func (i *ints) lock() int { return i.n }

type getter[T any] interface{ lock() T }

type held[T any] struct {
	src interface{ lock() T }
}

func read[T any](s interface{ lock() T }) T { return s.lock() }

func readAll[T any](more []T, s interface{ lock() T }) []T { return append(more, s.lock()) }

// The slot's interface names two parameters, in another order than the struct declares them.
type pair[K comparable, V comparable] struct {
	conv interface{ event(K) (V, bool) }
}

type table map[string]int

func (t table) event(k string) (int, bool) { v, ok := t[k]; return v, ok }

type inverse[K, V comparable] struct{ of pair[K, V] }

func (i *inverse[K, V]) event(v V) (K, bool) {
	var zero K
	got, ok := i.of.conv.event(zero)
	return zero, !ok && got != v
}

func swap[K, V comparable](p pair[K, V]) pair[V, K] { return pair[V, K]{conv: &inverse[K, V]{p}} }

// The call's type argument is inferred from the method of the value it passes.
func inferred() {
	fmt.Println(read(&ints{21}), read(value[string]{"r"}), read(&counter[bool]{true}))
	h := held[string]{src: value[string]{"s"}}
	fmt.Println(read(h.src), again(h).lock(), h.read(), readHeld(held[int]{src: &ints{22}}))
	fmt.Println(readAll([]int{3}, &ints{23}), local(), inner(24), inner("t"))
}

func (h held[T]) read() T { return read(h.src) }

func readHeld[T any](h held[T]) T { return read(h.src) }

func local() string {
	type source interface{ lock() string }
	var s source = value[string]{"u"}
	return read(s) + read[string](s)
}

func inner[T int | string](v T) T { return read(wrap(v).src) + read(value[T]{v}) }
