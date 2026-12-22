package impl

// Box is a generic struct whose pointer methods are promoted through embedding.
type Box[T any] struct {
	V T
}

// Self returns its receiver.
func (b *Box[T]) Self() *Box[T] { return b }

// Get returns the boxed value.
func (b *Box[T]) Get() T { return b.V }

// Holder embeds an instantiation of Box by pointer in Box's own package.
type Holder struct {
	*Box[*int]
}

// NewHolder returns a Holder over p.
func NewHolder(p *int) Holder { return Holder{&Box[*int]{V: p}} }
