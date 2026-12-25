package store

import "P3EA/store/kinds"

// An embedded interface of a subpackage, one method overridden.
type store struct {
	kinds.Store
	n int
}

func (s *store) Get(k string) string { s.n++; return "wrapped " + s.Store.Get(k) }

func New() kinds.Store { return &store{Store: kinds.Mem{}} }

func Count(s kinds.Store) int {
	if w, ok := s.(*store); ok {
		return w.n
	}
	return -1
}

func Direct() (string, int, int) {
	s := &store{Store: kinds.Mem{"a": "1"}}
	g := s.Get("a")
	return g, s.Put("b", "2"), s.n
}
