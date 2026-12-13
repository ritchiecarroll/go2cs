// Package atomic is named like sync/atomic, whose generic Pointer it holds.
package atomic

import "sync/atomic"

type Slots map[string]*atomic.Pointer[int]

func (s Slots) Set(k string, v int) Slots {
	p := new(atomic.Pointer[int])
	p.Store(&v)
	s[k] = p
	return s
}

func (s Slots) Get(k string) int {
	if p := s[k]; p != nil && p.Load() != nil {
		return *p.Load()
	}
	return -1
}
