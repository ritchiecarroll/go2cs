package loc

import "example.com/shapeio/be"

type Factory interface {
	Create() (be.Backend, error)
}

type factory[T be.Backend] struct {
	create func() (T, error)
}

func (f *factory[T]) Create() (be.Backend, error) { return f.create() }

func New[T be.Backend](create func() (T, error)) Factory { return &factory[T]{create: create} }

type Holder[T be.Backend] struct{ B T }

func (h *Holder[T]) Name() string { return h.B.Name() }
