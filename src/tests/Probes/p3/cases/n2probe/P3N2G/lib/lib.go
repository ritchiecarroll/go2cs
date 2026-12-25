package lib

type Counter struct{ N int }

func (c *Counter) Add(d int) { c.N += d }

type Box[T any] struct{ Items []T }

func (b *Box[T]) Put(v T) { b.Items = append(b.Items, v) }
