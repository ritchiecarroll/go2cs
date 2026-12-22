// Package lib declares self-referential constraints and generics over them; it never instantiates them.
package lib

type Lesser[T any] interface{ Less(T) bool }

type Tree[N any] interface {
	Children() []N
	Weight() int
}

type Heap[T Lesser[T]] struct{ Items []T }

func (h *Heap[T]) Push(v T) {
	h.Items = append(h.Items, v)
	for i := len(h.Items) - 1; i > 0 && h.Items[i].Less(h.Items[(i-1)/2]); i = (i - 1) / 2 {
		h.Items[i], h.Items[(i-1)/2] = h.Items[(i-1)/2], h.Items[i]
	}
}

func (h *Heap[T]) Top() T { return h.Items[0] }

func Min[T Lesser[T]](a, b T) T {
	if b.Less(a) {
		return b
	}
	return a
}

func MinOf[T Lesser[T]](s ...T) T {
	m := s[0]
	for _, v := range s[1:] {
		m = Min(m, v)
	}
	return m
}

func Sum[N Tree[N]](n N) int {
	total := n.Weight()
	for _, c := range n.Children() {
		total += Sum(c)
	}
	return total
}

// Counted meets the constraint for a type that embeds a pointer to it.
type Counted[T any] struct{ Calls int }

func (c *Counted[T]) Less(T) bool {
	c.Calls++
	return c.Calls > 1
}

func Lowest[T Lesser[T]](next func() T, seen func(T), n int) T {
	low := next()
	seen(low)
	for range n - 1 {
		v := next()
		seen(v)
		low = Min(low, v)
	}
	return low
}
