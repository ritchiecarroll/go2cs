package loser

type Value interface{ ~int | ~uint64 }

type Sequence[E Value] interface {
	At() E
	Next() bool
}

type node[E Value, S Sequence[E]] struct {
	value E
	items S
}

type Tree[E Value, S Sequence[E]] struct {
	max   E
	nodes []node[E, S]
}

func New[E Value, S Sequence[E]](seqs []S, max E) *Tree[E, S] {
	t := &Tree[E, S]{max: max}
	for _, s := range seqs {
		n := node[E, S]{items: s, value: max}
		if s.Next() {
			n.value = s.At()
		}
		t.nodes = append(t.nodes, n)
	}
	return t
}

func (t *Tree[E, S]) least() int {
	k := 0
	for i := range t.nodes {
		if t.nodes[i].value < t.nodes[k].value {
			k = i
		}
	}
	return k
}

func (t *Tree[E, S]) Winner() S { return t.nodes[t.least()].items }

func (t *Tree[E, S]) Pop() (E, bool) {
	n := &t.nodes[t.least()]
	v := n.value
	if v == t.max {
		return v, false
	}
	n.value = t.max
	if n.items.Next() {
		n.value = n.items.At()
	}
	return v, true
}
