package lib

import "unsafe"

type State struct {
	A [200]byte
	N int
}

// Mix is reached by this package's own call (Self).
func Mix(a *[25]uint64) {
	for i := range a {
		a[i] = a[i]*31 + uint64(i)
	}
}

// Only is given a view only by another package.
func Only(a *[25]uint64) {
	a[0] += 5
}

func (s *State) Self() {
	Mix((*[25]uint64)(unsafe.Pointer(&s.A)))
}
