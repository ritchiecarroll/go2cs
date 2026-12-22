package impl

// Box is a generic struct whose pointer methods a user type promotes through an alias embed.
type Box[T any] struct {
	V T
}

// Get returns the boxed value.
func (b *Box[T]) Get() T { return b.V }

// Set stores v.
func (b *Box[T]) Set(v T) { b.V = v }

// Self returns its receiver.
func (b *Box[T]) Self() *Box[T] { return b }

// Val returns the value through a value receiver.
func (b Box[T]) Val() T { return b.V }

// Plain is a non-generic struct with the same method shapes.
type Plain struct {
	N int
}

// Get returns the stored number.
func (p *Plain) Get() int { return p.N }

// Set stores n.
func (p *Plain) Set(n int) { p.N = n }

// Val returns the number through a value receiver.
func (p Plain) Val() int { return p.N }
