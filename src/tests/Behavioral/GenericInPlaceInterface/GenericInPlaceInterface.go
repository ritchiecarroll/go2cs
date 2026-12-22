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
	fmt.Println(h.src.Get())
	(&counter[int]{6}).put(&h)
	fmt.Println(h.src.Get())
	h.src = &counter[int]{7}
	fmt.Println(h.src.Get())
	k := held[int]{src: &ints{8}}
	fmt.Println(k.src.Get())
	k = held[int]{&ints{9}}
	fmt.Println(k.src.Get(), wrap("w").src.Get(), wrap(2.5).src.Get())
	var none held[string]
	fmt.Println(none.src == nil, k.src == nil)
	k.src.(*ints).n = 10
	fmt.Println(k.src.Get())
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
	fmt.Println(g.Get())
	h.src = g
	fmt.Println(h.src.Get(), h.src == g)
	var a any = h.src
	fmt.Println(a.(getter[int]).Get())
	o := held[int]{src: h.src}
	fmt.Println(o.src == h.src)
	q := made()
	h.src = q
	fmt.Println(h.src.Get(), h.src == q, read[int](q))
}

// made's result is the same Go type as held[int]'s field, written with no type parameter.
func made() interface{ Get() int } { return &ints{14} }

// The generic field's value moves back into slots of the closed shape, and of another generic declaration's.
func back() {
	h := held[int]{src: &ints{15}}
	var q interface{ Get() int } = h.src
	b := box{src: h.src}
	fmt.Println(q.Get(), b.src.Get(), q == h.src, take(h.src), again(h).Get())
	list := []interface{ Get() int }{h.src, q}
	named := map[string]interface{ Get() int }{"a": h.src}
	fmt.Println(list[0] == list[1], named["a"].Get())
	several := []held[int]{{src: q}, {q}, {&ints{16}}}
	fmt.Println(several[0].src.Get(), several[1].src == q, several[2].src.Get())
}

type box struct{ src interface{ Get() int } }

func take(x interface{ Get() int }) int { return x.Get() }

func again[T any](h held[T]) interface{ Get() T } { return h.src }

func pairs() {
	p := pair[string, int]{conv: table{"a": 1, "b": 2}}
	v, ok := p.conv.Lookup("b")
	fmt.Println(v, ok)
	v, ok = p.conv.Lookup("c")
	fmt.Println(v, ok)
	q := swap(p)
	fmt.Println(q.conv.Lookup(1))
}

type counter[T any] struct{ v T }

func (c *counter[T]) Get() T { return c.v }

func (c *counter[T]) hold() held[T]  { return held[T]{src: c} }
func (c *counter[T]) put(h *held[T]) { h.src = c }

type value[T any] struct{ v T }

func (g value[T]) Get() T { return g.v }

func wrap[U any](u U) held[U] { return held[U]{src: value[U]{u}} }

type ints struct{ n int }

func (i *ints) Get() int { return i.n }

type getter[T any] interface{ Get() T }

type held[T any] struct {
	src interface{ Get() T }
}

func read[T any](s interface{ Get() T }) T { return s.Get() }

func readAll[T any](more []T, s interface{ Get() T }) []T { return append(more, s.Get()) }

// The slot's interface names two parameters, in another order than the struct declares them.
type pair[K comparable, V comparable] struct {
	conv interface{ Lookup(K) (V, bool) }
}

type table map[string]int

func (t table) Lookup(k string) (int, bool) { v, ok := t[k]; return v, ok }

type inverse[K, V comparable] struct{ of pair[K, V] }

func (i *inverse[K, V]) Lookup(v V) (K, bool) {
	var zero K
	got, ok := i.of.conv.Lookup(zero)
	return zero, !ok && got != v
}

func swap[K, V comparable](p pair[K, V]) pair[V, K] { return pair[V, K]{conv: &inverse[K, V]{p}} }

// The call's type argument is inferred from the method of the value it passes.
func inferred() {
	fmt.Println(read(&ints{21}), read(value[string]{"r"}), read(&counter[bool]{true}))
	h := held[string]{src: value[string]{"s"}}
	fmt.Println(read(h.src), again(h).Get(), h.read(), readHeld(held[int]{src: &ints{22}}))
	fmt.Println(readAll([]int{3}, &ints{23}), local(), inner(24), inner("t"))
}

func (h held[T]) read() T { return read(h.src) }

func readHeld[T any](h held[T]) T { return read(h.src) }

func local() string {
	type source interface{ Get() string }
	var s source = value[string]{"u"}
	return read(s) + read[string](s)
}

func inner[T int | string](v T) T { return read(wrap(v).src) + read(value[T]{v}) }
