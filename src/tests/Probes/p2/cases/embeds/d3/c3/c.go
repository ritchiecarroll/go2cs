// Package c3: generic all the way.
package c3

type Getter[T any] interface {
	Get() T
	Name() string
}

type wrap[T any] struct{ Getter[T] }

type S[T any] struct {
	wrap[T]
	n int
}

type P[K comparable, T any] struct {
	*wrap[T]
	m map[K]T
}

func (p P[K, T]) Name() string { return "own name" }

type con struct{ wrap[string] }

type impl[T any] struct{ v T }

func (i impl[T]) Get() T       { return i.v }
func (i impl[T]) Name() string { return "impl" }

func Run() string {
	s := S[string]{wrap[string]{impl[string]{"v"}}, 2}
	p := P[int, string]{&wrap[string]{impl[string]{"w"}}, nil}
	c := con{wrap[string]{impl[string]{"c"}}}
	return s.wrap.Get() + p.Name() + p.wrap.Get() + c.wrap.Name()
}
