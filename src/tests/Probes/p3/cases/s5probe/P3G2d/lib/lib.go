package lib

type Box[T any] struct {
	V T
}

func (b *Box[T]) Self() *Box[T] { return b }
func (b *Box[T]) Get() T        { return b.V }

type Pair[K any, E any] struct {
	A K
	B E
}

func (p *Pair[K, E]) First() K  { return p.A }
func (p *Pair[K, E]) Second() E { return p.B }

type H1 struct{ Box[*int] }
type H2 struct{ *Pair[string, *int] }
type H3 struct{ *Box[**int] }

type PGetter interface{ Get() *int }

func Use(g PGetter) int { return *g.Get() }
