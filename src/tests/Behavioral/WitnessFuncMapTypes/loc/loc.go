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

type Held[S store.Surface] struct{ Surface S }

func (h Held[S]) Walk() (sum int, tag string) {
	corners := h.Surface.Corners()["all"]
	h.Surface.Grow(&corners[1])
	next := h.Surface.Turn(h.Surface.Move(corners[1]))

	for _, corner := range append(corners, h.Surface.At()) {
		sum += corner.X * corner.Y
	}

	for _, part := range h.Surface.Path() {
		sum += part.Step
	}

	return sum + next.X + 10*next.Y + 100*h.Surface.Each(nil) + 1000*h.Surface.Shape().Area(), h.Surface.Mark("a", "b").Tag
}
