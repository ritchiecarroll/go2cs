package lib

type Getter[T any] interface{ Get() T }

type Setter[T any] interface{ Set(T) }

type Box[T any] struct{ V T }

func (b Box[T]) Get() T { return b.V }

func (b *Box[T]) Set(v T) { b.V = v }

type Pair[A, B any] struct {
	A A
	B B
}

func (p Pair[A, B]) Get() B { return p.B }

type Conv[A, B any] interface{ Do(A) B }

type Ider[T any] struct{}

func (Ider[T]) Do(x T) T { return x }
