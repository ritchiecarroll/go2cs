package main

import "fmt"

type Item[T any] interface {
	Hash() int
	Equals(other T) bool
}

// A constraint with an unexported method.
type item[T any] interface {
	hash() int
	same(other T) bool
}

// A constraint that embeds another.
type Ord[T any] interface {
	Item[T]
	Less(other T) bool
}

type val int

func (v val) Hash() int         { return int(v) % 3 }
func (v val) Equals(o val) bool { return v == o }
func (v val) Less(o val) bool   { return v < o }
func (v val) hash() int         { return int(v) % 7 }
func (v val) same(o val) bool   { return v == o }

type name string

func (s name) Hash() int          { return len(s) }
func (s name) Equals(o name) bool { return s == o }

// An interface type as the type argument.
type self interface {
	Hash() int
	Equals(o self) bool
}

type one struct{ n int }

func (o one) Hash() int          { return o.n }
func (o one) Equals(x self) bool { return x.Hash() == o.n }

type Equal[T Item[T]] struct{ Calls int }

func (e *Equal[T]) Hash1(o T) int       { e.Calls++; return o.Hash() }
func (e *Equal[T]) Equals2(a, b T) bool { e.Calls++; return a.Equals(b) }

type low[T item[T]] struct{ seen int }

func (l *low[T]) Hash1(o T) int       { l.seen++; return o.hash() }
func (l *low[T]) Equals2(a, b T) bool { return a.same(b) }

type Sorter[T Ord[T]] struct{ swaps int }

func (s *Sorter[T]) Min(vs ...T) T {
	m := vs[0]
	for _, v := range vs[1:] {
		if v.Less(m) {
			m = v
			s.swaps++
		}
	}
	return m
}

type Two[A Item[A], B any] struct{ tag string }

func (t Two[A, B]) Key(a A, b B) string { return fmt.Sprint(t.tag, a.Hash(), b) }

type Both[A Item[A], B Item[B]] struct{}

func (Both[A, B]) Mix(a A, b B) int { return a.Hash()*10 + b.Hash() }

type Box[X any] struct{ x X }

func (b Box[X]) Get() X { return b.x }

type EV = Equal[val]

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func main() {
	l := &low[val]{}
	h1 := l.Hash1(9)
	q1 := l.Equals2(3, 3)
	line(1, h1, q1, l.seen)

	s := &Sorter[val]{}
	m1 := s.Min(5, 3, 4, 1)
	line(2, m1, s.swaps)

	t := Two[val, string]{tag: "t"}
	t2 := Two[name, []int]{}
	bo := Both[val, name]{}
	line(3, t.Key(4, "b"), t2.Key("abc", []int{1}), bo.Mix(5, "xy"), Both[name, name]{}.Mix("a", "bcd"))

	bx := Box[Equal[val]]{}
	inner := bx.Get()
	i1 := inner.Hash1(8)
	bp := Box[*Equal[name]]{x: &Equal[name]{}}
	i2 := bp.Get().Hash1("four")
	i3 := bp.x.Equals2("a", "a")
	line(4, i1, inner.Calls, bx.x.Calls, i2, i3, bp.x.Calls)

	var ev EV
	a1 := ev.Hash1(7)
	pe := &ev
	a2 := pe.Equals2(1, 2)
	evs := []EV{{}, {Calls: 5}}
	evs[1].Hash1(1)
	line(5, a1, a2, ev.Calls, evs[1].Calls, fmt.Sprintf("%T", ev))

	es := &Equal[self]{}
	s1 := es.Hash1(one{4})
	s2 := es.Equals2(one{4}, one{4})
	s3 := es.Equals2(one{4}, one{5})
	line(6, s1, s2, s3, es.Calls)
}
