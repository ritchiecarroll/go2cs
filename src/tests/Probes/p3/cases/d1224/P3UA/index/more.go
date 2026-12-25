package index

import "P3UA/alt/loser"

// Thing names the other package called loser in a signature of a type that takes the first one's witness.
func (c *Counted[T]) Thing(n int) loser.Thing { return loser.Make(n + c.t.Count()) }

func (m *Merged[T]) First() (first T, ok bool) {
	if len(m.p) == 0 {
		return first, false
	}
	return m.p[0], true
}

func (m *Merged[T]) Each(visit func(T) bool, extra ...T) int {
	n := 0
	for _, p := range append(m.p, extra...) {
		if visit(p) {
			n++
		}
	}
	return n
}
