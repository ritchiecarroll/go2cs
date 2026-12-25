package store

import "P3EB/store/kinds"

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

func Direct() (string, int, int) {
	s := &keeper{Store: kinds.Mem{"a": "1"}}
	g := s.Get("a")
	return g, s.Put("b", "2"), s.n
}
