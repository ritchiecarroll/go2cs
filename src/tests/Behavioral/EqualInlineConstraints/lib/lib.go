// Package lib writes one constraint in place on several declarations, exported and not, and calls one from another.
package lib

type num interface{ ~int | ~float64 }

func add[T interface{ Add(T) T }](a, b T) T { return a.Add(b) }

// Sum's constraint is add's, with another name for its parameter.
func Sum[U interface{ Add(U) U }](xs ...U) (r U) {
	for i, x := range xs {
		if i == 0 {
			r = x
		} else {
			r = add(r, x)
		}
	}
	return
}

type Box[T interface{ Add(T) T }] struct{ V T }

func (b *Box[T]) Grow(x T) { b.V = add(b.V, x) }

func next[T interface {
	num
	Add(T) T
}](a T) T {
	return a.Add(a + 1)
}

type Pair[T interface {
	num
	Add(T) T
}] struct{ A, B T }

func (p Pair[T]) Sum() T { return next(p.A).Add(p.B) }

// Conv and Back have one constraint, with their parameters in another order.
type Conv[A any, B interface{ From(A) B }] struct {
	A A
	B B
}

type Back[B interface{ From(A) B }, A any] struct {
	A A
	B B
}

func conv[A any, B interface{ From(A) B }](a A, b B) B { return b.From(a) }

func (c Conv[A, B]) Do() B { return conv(c.A, c.B) }

func (c Back[B, A]) Do() B { return conv(c.A, c.B) }

// Turn has Back's order in a function.
func Turn[B interface{ From(A) B }, A any](b B, a A) B { return conv(a, b) }

// Named and nameOf have a constraint that names no parameter.
type Named[T interface{ Name() string }] struct{ V T }

func nameOf[T interface{ Name() string }](v T) string { return v.Name() }

func (n Named[T]) Name() string { return nameOf(n.V) }

type IDs[T interface {
	~int
	ID() string
}] struct{ V T }

func idOf[T interface {
	~int
	ID() string
}](v T) string {
	return v.ID()
}

func (n IDs[T]) ID() string { return idOf(n.V) }
