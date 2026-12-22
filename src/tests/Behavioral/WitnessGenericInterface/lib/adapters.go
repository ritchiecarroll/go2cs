package lib

// HandlerFunc is a generic func type that implements the interface.
type HandlerFunc[T Object] func(o T)

func (f HandlerFunc[T]) OnAdd(o T) { f(o) }

// Handlers holds the interface in a map.
type Handlers[T Object] map[string]Handler[T]

func (s Handlers[T]) All(o T) int {
	for _, h := range s {
		h.OnAdd(o)
	}
	return len(o.Name())
}

// Chain embeds the interface and answers itself.
type Chain[T Object] interface {
	Handler[T]
	With(h Handler[T]) Chain[T]
}

// Both hands two type parameters to one interface.
func Both[A, B Object](a Handler[A], b Handler[B], x A, y B) {
	a.OnAdd(x)
	b.OnAdd(y)
}

type seen[T Object] struct{ names []string }

func (s *seen[T]) OnAdd(o T) { s.names = append(s.names, o.Name()) }

// Locally converts to the interface and to one of its own inside a generic function.
func Locally[T Object](o T) string {
	type adder interface{ OnAdd(o T) }

	s := &seen[T]{}
	var a adder = s
	a.OnAdd(o)

	var h Handler[T] = s
	h.OnAdd(o)

	if _, ok := any(h).(adder); !ok {
		return "not an adder"
	}
	if g, ok := any(s).(Handler[T]); ok {
		g.OnAdd(o)
	}
	return s.names[0] + s.names[1] + s.names[2]
}

// HandlerOf, Box and Boxes are generic aliases of the interface, a struct and a map of it.
type HandlerOf[T Object] = Handler[T]

type Tin[T Object] struct{ V T }

func (b *Tin[T]) Name() string { return "box " + b.V.Name() }

type Box[T Object] = Tin[T]

type Boxes[T Object] = map[string]Box[T]
