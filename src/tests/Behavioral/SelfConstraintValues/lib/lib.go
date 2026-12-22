package lib

import "SelfConstraintValues/meet"

type Comparer[T any] interface{ Compare(T) int }

type Tree[E Comparer[E]] struct{ Items []E }

func (t *Tree[E]) Insert(v E) {
	i := 0
	for i < len(t.Items) && t.Items[i].Compare(v) < 0 {
		i++
	}
	t.Items = append(t.Items[:i], append([]E{v}, t.Items[i:]...)...)
}

func MaxOf[E Comparer[E]](s []E) E {
	m := s[0]
	for _, v := range s {
		if v.Compare(m) > 0 {
			m = v
		}
	}
	return m
}

func Max[E Comparer[E]](a, b E) E {
	if a.Compare(b) < 0 {
		return b
	}
	return a
}

// Cents is instantiated nowhere in lib; Money is, by Own.
type Cents int

func (a Cents) Compare(b Cents) int { return int(a - b) }

type Money struct{ C Cents }

func (a Money) Compare(b Money) int { return a.C.Compare(b.C) }

func (a Money) Meet(b Money) Money {
	if b.C < a.C {
		return b
	}
	return a
}

var Own Tree[Money]

type Ref struct{ C Cents }

func (a *Ref) Compare(b *Ref) int { return a.C.Compare(b.C) }

// Low's constraint is meet's.
type Low[E meet.Meeter[E]] struct{ V E }

func (l *Low[E]) Meet(e E) { l.V = l.V.Meet(e) }

// Source holds its E behind a func.
type Source[E Comparer[E]] struct{ Next func() E }

func (s Source[E]) Bigger() E { return Max(s.Next(), s.Next()) }
