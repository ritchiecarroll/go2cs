package index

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
