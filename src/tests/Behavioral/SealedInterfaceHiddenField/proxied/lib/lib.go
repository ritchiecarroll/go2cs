package lib

import "fmt"

type J[E any] interface {
	g() E
	set(p []E, m map[string]E) (E, error)
	all(xs ...E) int
	mark()
}
type Box[E any] struct{ V E }

func (b Box[X]) g() X { return b.V }
func (b *Box[X]) set(p []X, m map[string]X) (X, error) {
	old := b.V
	b.V = p[0]
	m["k"] = old
	return old, nil
}
func (b Box[E]) all(xs ...E) int { return len(xs) }
func (Box[E]) mark()             {}

func Run[E any](j J[E], v E) string {
	m := map[string]E{}
	old, err := j.set([]E{v}, m)
	j.mark()
	return fmt.Sprint(j.g(), old, err, len(m), j.all(v, v, v))
}

type G[E any] interface{ g() E }

func Get[E any](j G[E]) E       { return j.g() }
func GetX[E any, X G[E]](j X) E { return j.g() }

type low[T any] struct{ v T }

func (l low[T]) g() T { return l.v }

type Hid[A, B any] struct {
	low[B]
	a A
}

func NewHid[A, B any](a A, b B) Hid[A, B] { return Hid[A, B]{low[B]{b}, a} }

type getter[T any] interface{ g() T }
type mid[T any] struct{ getter[T] }
type Deep[T any] struct{ mid[T] }

func NewDeep[T any](v T) Deep[T] { return Deep[T]{mid[T]{low[T]{v}}} }

type Pair[K comparable, V any] struct {
	K K
	V V
}

func (p Pair[A, B]) g() func(A) (B, bool) {
	return func(a A) (B, bool) { return p.V, a == p.K }
}

type Hol[T any] struct{ getter[T] }

func NewHol[T any](v T) Hol[T] { return Hol[T]{low[T]{v}} }

type Holder[T any, X G[T]] struct{ X X }

func (h Holder[T, X]) Ask() T { return h.X.g() }

type I interface{ g() string }
type impl interface{ g() string }
type T struct{ impl }

func NewT(s string) T        { return T{low[string]{s}} }
func Two[X I](a, b X) string { return a.g() + b.g() }

type Set[X I] struct{ xs []X }

func (s *Set[X]) Add(x X) *Set[X] { s.xs = append(s.xs, x); return s }
func (s *Set[X]) All() (r string) {
	for _, x := range s.xs {
		r += x.g()
	}
	return
}
