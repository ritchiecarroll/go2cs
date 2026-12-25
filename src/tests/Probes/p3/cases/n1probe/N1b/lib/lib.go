package lib

type Box[T any] struct {
	items []T
	Tag   string
}

func (b *Box[T]) Put(v T)   { b.items = append(b.items, v) }
func (b Box[T]) Len() int   { return len(b.items) }
func (b Box[T]) At(i int) T { return b.items[i] }

type Two[K comparable, V any] struct {
	Key K
	Val V
}
