package lib

type Item[T any] interface {
	Hash() int
	Equals(other T) bool
}

// Fields do not name T, methods do: pointer receiver.
type Equal[T Item[T]] struct{ Calls int }

func (e *Equal[T]) Hash1(o T) int       { e.Calls++; return o.Hash() }
func (e *Equal[T]) Equals2(a, b T) bool { e.Calls++; return a.Equals(b) }

// The same with value receivers and no field.
type Plain[T Item[T]] struct{}

func (Plain[T]) Hash1(o T) int       { return o.Hash() + 1 }
func (Plain[T]) Equals2(a, b T) bool { return a.Equals(b) }

type Key int

func (k Key) Hash() int         { return int(k) % 5 }
func (k Key) Equals(o Key) bool { return k == o }

func Use[T Item[T]](e *Equal[T], vs ...T) (n int) {
	for _, v := range vs {
		n += e.Hash1(v)
	}
	return n
}

func New[T Item[T]]() *Equal[T] { return &Equal[T]{} }
