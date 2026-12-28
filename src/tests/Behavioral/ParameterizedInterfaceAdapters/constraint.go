package main

import "fmt"

// A type that meets a constraint implements the interface itself, in one choice of its parameters. Its conversions to the
// same interface take the adapter class. A package can have both for one pair.

type quad[A, B any] struct {
	a A
	b B
}

func (q quad[A, B]) Name() string { return fmt.Sprintf("%T %T", q.a, q.b) }
func (q quad[A, B]) Get() B       { return q.b }

type counted[A, B any] struct{ n int }

func (c *counted[A, B]) Name() string { c.n++; return fmt.Sprint("counted ", c.n) }

type single[E any] struct{ e E }

func (s single[E]) Name() string { return fmt.Sprintf("single %T", s.e) }

type bare struct{ s string }

func (b bare) Name() string { return b.s }

func nameOf[T any, N Option[T]](t T, n N) string { return fmt.Sprintf("%T:%s", t, n.Name()) }
func getOf[K, V any, G Getter[K, V]](k K, g G) V { return g.Get() }
func heldAs[T any, N Option[T]](n N) (Option[T], bool) {
	o, ok := any(n).(Option[T])
	return o, ok
}

func quads[A, B any](a A, b B) (string, Getter[A, B], Getter[string, B], B) {
	q := quad[A, B]{a, b}
	var x Option[A] = q
	var y Option[B] = q
	var z Option[string] = q
	return nameOf(a, q) + ", " + nameOf(b, q) + ", " + x.Name() + ", " + y.Name() + ", " + z.Name(), q, q, getOf[A, B](a, q)
}

func countedBoth[A, B any](a A) (string, int) {
	c := &counted[A, B]{}
	var x Option[A] = c
	var y Option[B] = c
	s := nameOf(a, c) + x.Name() + y.Name()
	return s, c.n
}

func onlyConstraint[E any](e E) string {
	return nameOf(e, single[E]{e}) + " " + nameOf("s", single[E]{e})
}

func bareBoth[T any](t T) string {
	var x Option[T] = bare{"x"}
	return nameOf(t, bare{"y"}) + x.Name()
}

func asConstraints() {
	s, g, h, v := quads(1, "s")
	fmt.Println(s, g.Get(), h.Get(), v)
	s, _, _, _ = quads(2.5, "t")
	fmt.Println(s)
	fmt.Println(countedBoth[int, string](4))
	fmt.Println(onlyConstraint(3), onlyConstraint("q"))
	fmt.Println(bareBoth(uint8(1)), nameOf("s", bare{"p"}), nameOf(1.5, &counted[int, bool]{}))

	b := single[int]{5}
	var c Option[int] = b
	var d Option[string] = b
	fmt.Println(nameOf(1, b), nameOf("s", b), c.Name(), d.Name(), c == Option[int](b), any(c) == any(d))
	o, ok := heldAs[int](b)
	fmt.Println(o.Name(), ok)
	_, isSingle := any(d).(single[int])
	fmt.Printf("%T %T %v\n", c, d, isSingle)
}
