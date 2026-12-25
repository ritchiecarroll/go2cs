package lib

type mile int

type queue[T any] struct {
	Items []struct {
		V T
		M mile
	}
	at struct{ K T }
}

func (q *queue[T]) push(v T) {
	q.Items = append(q.Items, struct {
		V T
		M mile
	}{v, 1})
}

func take[T any](p *struct{ Q T }) T { return p.Q }

func First2[T ~int](v T) int { x := struct{ Q T }{v}; return int(take(&x)) }

func Hold2[T any](v T) *struct{ Q T } { return &struct{ Q T }{v} }

func Last[E any](v ...E) struct {
	V E
	M mile
} {
	var q queue[E]
	for _, x := range v {
		q.push(x)
	}
	return q.Items[len(q.Items)-1]
}

func swap[A, B any](p *struct {
	X A
	Y B
}) (B, A) {
	return p.Y, p.X
}

type Pair[A, B any] struct {
	In struct {
		X A
		Y B
	}
}

func (p Pair[A, B]) Swapped() (B, A) { return swap(&p.In) }

func (p Pair[A, B]) Get() struct {
	X A
	Y B
} {
	return p.In
}

func Rev[B, A any](a A, b B) struct {
	X A
	Y B
} {
	return struct {
		X A
		Y B
	}{a, b}
}
