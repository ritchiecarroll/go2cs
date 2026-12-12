package check

import "WitnessCrossFamily/api"

// Store is a carrier whose witnesses check declares for api.Object, which api does not publish.
type Store[T api.Object] struct{ items []T }

func (s *Store[T]) Add(x T) { s.items = append(s.items, x) }

func (s Store[T]) Names() []string {
	var out []string
	for _, x := range s.items {
		out = append(out, x.GetName())
	}
	return out
}

// Default instantiates Store at a pointer in check's own source, so check emits that pair's witness.
func Default() Store[*api.Node] {
	var s Store[*api.Node]
	s.Add(&api.Node{Name: "d"})
	return s
}

// Wrap builds a Store from its own T: the value's dynamic type carries the witness Wrap is handed.
func Wrap[T api.Object](x T) any {
	var s Store[T]
	s.Add(x)
	return s
}
