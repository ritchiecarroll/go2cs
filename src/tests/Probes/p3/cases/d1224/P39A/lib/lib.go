// Unnamed structs over type parameters that an unexported declaration writes first and an exported one names later.
package lib

func take[T any](p *struct{ Q T }) T { return p.Q }

func Hold[T any](v T) *struct{ Q T } { return &struct{ Q T }{v} }

func Use[T any](v T) T { return take(Hold(v)) }

type queue[T any] struct{ Items []struct{ V T } }

func (q *queue[T]) push(v T) { q.Items = append(q.Items, struct{ V T }{v}) }

func Pair[E any](v E) struct{ V E } { return struct{ V E }{v} }

func Queue[T any](vs ...T) []struct{ V T } {
	q := &queue[T]{}
	for _, v := range vs {
		q.push(v)
	}
	return q.Items
}

func both[A, B any](a A, b B) struct {
	L A
	R B
} {
	return struct {
		L A
		R B
	}{a, b}
}

func Both[K comparable, V any](k K, v V) struct {
	L K
	R V
} {
	return both(k, v)
}

func fill[T any](w T) struct{ W T } { return struct{ W T }{w} }

type Box[T any] struct{ In struct{ W T } }

func NewBox[T any](w T) Box[T] { return Box[T]{fill(w)} }

func (b Box[T]) Get() struct{ W T } { return b.In }

type inner struct{ n int }

func (i inner) N() int { return i.n }

func wrap[T any](v T, n int) struct {
	V T
	I inner
} {
	return struct {
		V T
		I inner
	}{v, inner{n}}
}

func Wrap[T any](v T, n int) struct {
	V T
	I inner
} {
	return wrap(v, n)
}

func deep[T any](v T) struct{ D struct{ E []T } } {
	var r struct{ D struct{ E []T } }
	r.D.E = []T{v, v}
	return r
}

func Deep[T any](v T) struct{ D struct{ E []T } } { return deep(v) }

// Controls: a lift that no exported declaration names; an exported one alone.
func hidden[T any](v T) struct{ H T } { return struct{ H T }{v} }

func Hidden[T any](v T) T { return hidden(v).H }

func Alone[T any](v T) struct{ Only T } { return struct{ Only T }{v} }
