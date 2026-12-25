package lib

type Plain struct{ Tag string }

type Box[T any] struct {
	items []T
	Tag   string
}

func (b Box[T]) Len() int { return len(b.items) }
