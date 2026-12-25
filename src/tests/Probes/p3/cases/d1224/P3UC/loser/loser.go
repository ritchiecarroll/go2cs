package loser

type Sequence[E int | uint64] interface {
	At() E
	Next() bool
}

type Tree[E int | uint64, S Sequence[E]] struct{ seqs []S }

func New[E int | uint64, S Sequence[E]](s []S) *Tree[E, S] { return &Tree[E, S]{s} }

func (t *Tree[E, S]) Sum() E {
	var sum E
	for _, s := range t.seqs {
		for s.Next() {
			sum += s.At()
		}
	}
	return sum
}
