package lib

type Box[T any] struct {
	V T
}

func (b *Box[T]) Self() *Box[T] { return b }
func (b *Box[T]) Get() T        { return b.V }
func (b *Box[T]) Set(v T)       { b.V = v }
func (b Box[T]) Val() T         { return b.V }
func (b *Box[T]) IsNil() bool   { return b == nil }

type Crate[T any] struct {
	C T
	N int
}

func (c *Crate[T]) Self() *Crate[T] { return c }
func (c *Crate[T]) Open() T {
	c.N++
	return c.C
}

type Pair[K comparable, E any] struct {
	A K
	B E
}

func (p *Pair[K, E]) First() K { return p.A }
func (p *Pair[K, E]) Swap(v E) E {
	old := p.B
	p.B = v
	return old
}
