package store

import "P3EH/store/kinds"

// An embedded interface of a subpackage, one method overridden.
type keeper struct {
	kinds.Store
	n int
}

func (s *keeper) Get(k string) string { s.n++; return "wrapped " + s.Store.Get(k) }

func New() kinds.Store { return &keeper{Store: kinds.Mem{}} }

func Count(s kinds.Store) int {
	if w, ok := s.(*keeper); ok {
		return w.n
	}
	return -1
}

type linker interface{ Link(o *keeper) *keeper }

type self struct{}

func (self) Link(o *keeper) *keeper { o.n += 10; return o }

// A promoted method whose signature names the type named like the package.
type chain struct {
	linker
	hops int
}

func Chain() int {
	c := chain{linker: self{}}
	s := &keeper{Store: kinds.Mem{}}
	var l linker = c
	return l.Link(c.Link(s)).n
}

func Direct() (string, int, int) {
	s := &keeper{Store: kinds.Mem{"a": "1"}}
	g := s.Get("a")
	return g, s.Put("b", "2"), s.n
}
