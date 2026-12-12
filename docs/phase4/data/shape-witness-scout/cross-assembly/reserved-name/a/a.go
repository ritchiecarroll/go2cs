package a

type Object interface{ GetName() string }

type Store[T Object] struct{ items []T }

func (s *Store[T]) Add(t T) { s.items = append(s.items, t) }
func (s *Store[T]) Names() string {
	out := ""
	for _, t := range s.items {
		out += t.GetName()
	}
	return out
}

type local struct{ n string }

func (l *local) GetName() string { return l.n }

type ObjectΔshapeOf[T any] struct{ x T }
type ObjectΔshapeDyn struct{ y int }

func Run() string { var s Store[*local]; s.Add(&local{"l"}); _ = ObjectΔshapeOf[int]{}; _ = ObjectΔshapeDyn{}; return s.Names() }
