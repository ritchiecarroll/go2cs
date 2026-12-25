package loc

import "shape/be"

type Factory interface {
	Create() (be.Backend, error)
}
type factory[T be.Backend] struct {
	create func() (T, error)
}

func (f *factory[T]) Create() (be.Backend, error) { return f.create() }

// New gives a factory of T; this package does not import io.
func New[T be.Backend](create func() (T, error)) Factory { return &factory[T]{create: create} }
