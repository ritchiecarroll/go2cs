// Package loc holds a store.Backend and a store.Codec by their concrete types. It imports only store.
package loc

import "WitnessFuncMapTypes/store"

type Factory interface {
	Create() (store.Backend, error)
	Describe() string
}

type factory[T store.Backend] struct {
	create func() (T, error)
}

func (f *factory[T]) Create() (store.Backend, error) { return f.create() }

func (f *factory[T]) Describe() string {
	t, err := f.create()

	if err != nil {
		return err.Error()
	}

	n := 0

	if err := t.List(func(info store.Info) error { n += info.N; return nil }); err != nil {
		return err.Error()
	}

	return t.Name() + "."[:n/n]
}

func New[T store.Backend](create func() (T, error)) Factory { return &factory[T]{create: create} }

type Reader[E any, C store.Codec[E]] struct{ Codec C }

func (r *Reader[E, C]) Names() int { return len(r.Codec.All()) }

func (r *Reader[E, C]) Held() store.Codec[E] { return r.Codec }
