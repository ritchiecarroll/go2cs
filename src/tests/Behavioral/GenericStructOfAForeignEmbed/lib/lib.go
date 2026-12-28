package lib

import "fmt"

type Named interface{ Name() string }

type Base struct{ N int }

func (b Base) Name() string { return fmt.Sprint("b", b.N) }

type Counter struct{ N int }

func (c *Counter) Name() string { c.N++; return fmt.Sprint("c", c.N) }

type Holder[T any] struct{ V T }

func (h Holder[T]) Name() string { return fmt.Sprint("h", h.V) }

type Mid struct {
	Base
	M int
}

// Deep has the method two levels down, from an interface that no other package can name.
type Deep struct{ inner }
type inner struct{ hidden }
type hidden interface{ Name() string }

func NewDeep(n int) Deep { return Deep{inner{Base{n}}} }

type Linked struct{ *Counter }

func Show[N Named](ns []N) (r string) {
	for _, n := range ns {
		r += n.Name() + " "
	}
	return
}

func Many[N Named](ns ...N) string { return Show(ns) }

// Loop calls f before it reads each element: what f stores is what it reads.
func Loop[N Named](ns []N, f func(int)) (r string) {
	for i := range ns {
		f(i)
		r += ns[i].Name() + " "
	}
	return
}

type Shelf[N Named] struct{ all []N }

func (s *Shelf[N]) Put(n N)      { s.all = append(s.all, n) }
func (s *Shelf[N]) Text() string { return Many(s.all...) }
