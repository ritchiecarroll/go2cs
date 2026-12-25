package lib

type Box[T any] struct {
	V T
}

func (b *Box[T]) Get() T { return b.V }

type H struct{ *Box[*int] }

func (h H) Deref() int { return *h.V }
