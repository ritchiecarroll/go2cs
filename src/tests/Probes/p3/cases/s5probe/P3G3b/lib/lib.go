package lib

type Box[T any] struct {
	V T
}

func (b *Box[T]) Get() T { return b.V }

type HV struct{ Box[*int] }

func (h *HV) Bump() { *h.V++ }
