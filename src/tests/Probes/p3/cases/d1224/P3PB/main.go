package main

import "fmt"

type Item[T any] interface {
	Hash() int
	Equals(other T) bool
}

type Comparator[T any] interface {
	Hash1(o T) int
	Equals2(a, b T) bool
}

// Fields do not name T, pointer methods do.
type Equal[T Item[T]] struct{ Calls int }

func (e *Equal[T]) Hash1(o T) int       { e.Calls++; return o.Hash() }
func (e *Equal[T]) Equals2(a, b T) bool { e.Calls++; return a.Equals(b) }

// No fields, value methods.
type Plain[T Item[T]] struct{}

func (Plain[T]) Hash1(o T) int       { return o.Hash() * 2 }
func (Plain[T]) Equals2(a, b T) bool { return a.Equals(b) }

// A field names T.
type Held[T Item[T]] struct {
	last T
	n    int
}

func (h *Held[T]) Hash1(o T) int       { h.last = o; h.n++; return o.Hash() }
func (h *Held[T]) Equals2(a, b T) bool { return a.Equals(b) && h.last.Equals(b) }

// No method names T.
type Count[T Item[T]] struct{ n int }

func (c *Count[T]) Inc() int { c.n++; return c.n }

// Methods name T in a slice, a func and a result.
type Maker[T Item[T]] struct{ made int }

func (m *Maker[T]) Pick(vs []T) T { m.made++; return vs[len(vs)-1] }
func (m *Maker[T]) Each(vs []T, f func(T) int) (t int) {
	for _, v := range vs {
		t += f(v)
	}
	return
}

// A nested struct field without T.
type Deep[T Item[T]] struct {
	in struct{ k int }
}

func (d Deep[T]) Twice(v T) int { return 2*v.Hash() + d.in.k }

type num struct{ n int }

func (a *num) Hash() int          { return a.n % 4 }
func (a *num) Equals(b *num) bool { return a.n == b.n }

type val int

func (v val) Hash() int         { return int(v) % 3 }
func (v val) Equals(o val) bool { return v == o }

type Store[T any, C Comparator[T]] struct {
	by  map[int][]T
	cmp C
}

func NewStore[T any, C Comparator[T]](cmp C) *Store[T, C] {
	return &Store[T, C]{by: map[int][]T{}, cmp: cmp}
}

func (s *Store[T, C]) Put(v T) (T, bool) {
	h := s.cmp.Hash1(v)
	for _, have := range s.by[h] {
		if s.cmp.Equals2(have, v) {
			return have, true
		}
	}
	s.by[h] = append(s.by[h], v)
	return v, false
}

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func direct[T Item[T]](e *Equal[T], a, b T) (int, bool, int) {
	return e.Hash1(a), e.Equals2(a, b), e.Calls
}

func viaIface[T any](c Comparator[T], a, b T) (int, bool) { return c.Hash1(a), c.Equals2(a, b) }

func viaParam[T any, C Comparator[T]](c C, a, b T) (int, bool) { return c.Hash1(a), c.Equals2(a, b) }

func fresh[T Item[T]](a, b T) (int, bool, int) {
	var e Equal[T]
	p := &e
	h := p.Hash1(a)
	q := e.Equals2(a, b)
	return h, q, e.Calls
}

func plain[T Item[T]](a, b T) (int, bool) {
	var p Plain[T]
	return p.Hash1(a), Plain[T]{}.Equals2(a, b)
}

func main() {
	e := &Equal[*num]{}
	h1 := e.Hash1(&num{5})
	q1 := e.Equals2(&num{1}, &num{1})
	line(1, h1, q1, e.Calls)

	d1, d2, d3 := direct(e, &num{6}, &num{7})
	ev := &Equal[val]{}
	d4, d5, d6 := direct(ev, 4, 4)
	line(2, d1, d2, d3, d4, d5, d6, ev.Calls)

	i1, i2 := viaIface[*num](e, &num{9}, &num{9})
	i3, i4 := viaIface[val](&Equal[val]{}, 5, 6)
	i5, i6 := viaIface[val](Plain[val]{}, 5, 5)
	line(3, i1, i2, i3, i4, i5, i6, e.Calls)

	p1, p2 := viaParam[val, Plain[val]](Plain[val]{}, 7, 7)
	p3, p4 := viaParam[val, Comparator[val]](&Equal[val]{}, 8, 9)
	p5, p6 := viaParam[*num, Comparator[*num]](e, &num{2}, &num{2})
	line(4, p1, p2, p3, p4, p5, p6)

	f1, f2, f3 := fresh[val](10, 10)
	f4, f5, f6 := fresh(&num{3}, &num{4})
	g1, g2 := plain[val](11, 12)
	g3, g4 := plain(&num{6}, &num{6})
	line(5, f1, f2, f3, f4, f5, f6, g1, g2, g3, g4)

	s := NewStore[val, Plain[val]](Plain[val]{})
	_, t1 := s.Put(3)
	_, t2 := s.Put(3)
	si := NewStore[*num, Comparator[*num]](e)
	_, t3 := si.Put(&num{1})
	_, t4 := si.Put(&num{1})
	line(6, t1, t2, t3, t4, len(s.by), len(si.by), fmt.Sprintf("%T %T", s, si))

	hd := &Held[val]{}
	k1 := hd.Hash1(4)
	k2 := hd.Equals2(4, 4)
	k3 := hd.Equals2(5, 5)
	hn := &Held[*num]{}
	k4 := hn.Hash1(&num{7})
	line(7, k1, k2, k3, hd.n, hd.last, k4, hn.last.n)

	c := &Count[val]{}
	c.Inc()
	mk := &Maker[*num]{}
	last := mk.Pick([]*num{{1}, {2}})
	sum := mk.Each([]*num{{5}, {6}}, func(n *num) int { return n.Hash() })
	mv := &Maker[val]{}
	dp := Deep[val]{}
	dp.in.k = 1
	line(8, c.Inc(), last.n, sum, mk.made, mv.Pick([]val{1, 9}), mv.Each([]val{4, 5}, val.Hash), dp.Twice(5), Deep[*num]{}.Twice(&num{3}))

	var a any = e
	_, isE := a.(*Equal[*num])
	_, isV := a.(*Equal[val])
	cmp, isC := a.(Comparator[*num])
	kind := "other"
	switch a.(type) {
	case *Equal[val]:
		kind = "val"
	case *Equal[*num]:
		kind = "num"
	}
	m := map[any]int{e: 1, Plain[val]{}: 2, *ev: 3}
	line(9, isE, isV, isC, cmp.Hash1(&num{5}), kind, m[e], m[Plain[val]{}], m[Equal[val]{Calls: ev.Calls}], fmt.Sprintf("%T %T %T %v", e, Plain[val]{}, hd, *ev))

	es := []*Equal[*num]{e, {}}
	fn := e.Hash1
	fe := (*Equal[*num]).Equals2
	ar := [2]Equal[val]{}
	ar[1].Hash1(2)
	cp := ar
	cp[1].Hash1(2)
	r1, r2 := fn(&num{6}), fe(es[1], &num{1}, &num{2})
	line(10, len(es), r1, r2, es[1].Calls, ar[1].Calls, cp[1].Calls, ar == cp)
}
