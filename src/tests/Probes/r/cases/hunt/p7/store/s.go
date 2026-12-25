package store

import "example.com/p7/store/kinds"

// store overrides two methods of the store it wraps.
type store struct {
	kinds.Store
	puts int
}

func (s store) Put(k, v string) int { return s.Store.Put(k, "["+v+"]") * 100 }
func (s store) Name() string        { return "wrapped " + s.Store.Name() }

func New() (kinds.Store, func() int) {
	s := &store{Store: &kinds.Mem{M: map[string]string{}}}
	return s, func() int { return s.puts }
}
