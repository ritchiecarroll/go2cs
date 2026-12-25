package lib

type Box[T any] struct {
	V T
}

func (b *Box[T]) Get() T { return b.V }

type Mid struct{ *Box[int] }
type Outer struct{ *Mid }

func (o Outer) Twice() int { return o.Get() * 2 }
