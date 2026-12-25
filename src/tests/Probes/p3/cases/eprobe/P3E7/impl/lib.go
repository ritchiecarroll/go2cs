package impl

// Box is a generic struct with pointer and value methods.
type Box[T any] struct {
	V T
}

func (b *Box[T]) Get() T  { return b.V }
func (b *Box[T]) Set(v T) { b.V = v }
func (b Box[T]) Val() T   { return b.V }

// Plain is a non-generic struct with the same method shapes.
type Plain struct {
	N int
}

func (p *Plain) Get() int  { return p.N }
func (p *Plain) Set(n int) { p.N = n }
func (p Plain) Val() int   { return p.N }
