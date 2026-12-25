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

func viaParam[T any, C Comparator[T]](c C, a, b T) (int, bool) { return c.Hash1(a), c.Equals2(a, b) }

type Outer[T Item[T]] struct {
	Store *Store[T, *Equal[T]]
	Own   Equal[T]
}

func NewOuter[T Item[T]]() *Outer[T] {
	o := &Outer[T]{}
	o.Store = NewStore[T, *Equal[T]](&o.Own)
	return o
}

func generic[T Item[T]](vs ...T) (int, int) {
	s := NewStore[T, *Equal[T]](new(Equal[T]))
	for _, v := range vs {
		s.Put(v)
	}
	return len(s.by), s.cmp.Calls
}

func heldGeneric[T Item[T]](vs ...T) (int, int) {
	h := &Held[T]{}
	s := NewStore[T, *Held[T]](h)
	for _, v := range vs {
		s.Put(v)
	}
	return len(s.by), h.n
}

type Pair[T any, A Comparator[T], B Comparator[T]] struct {
	a A
	b B
}

func (p *Pair[T, A, B]) Both(x, y T) (bool, bool) { return p.a.Equals2(x, y), p.b.Equals2(x, y) }

type sizer[T any] interface{ Size(T) int }

type sized[T fmt.Stringer] struct{ extra int }

func (s *sized[T]) Size(v T) int { return len(v.String()) + s.extra }

type label string

func (l label) String() string { return "<" + string(l) + ">" }

type box[T any, S sizer[T]] struct {
	v T
	s S
}

func (b *box[T, S]) total() int { return b.s.Size(b.v) }

func measure[T any, S sizer[T]](s S, vs ...T) (n int) {
	for _, v := range vs {
		n += s.Size(v)
	}
	return n
}

func each[T fmt.Stringer](vs ...T) int { return measure[T, *sized[T]](&sized[T]{10}, vs...) }

func kind(v any) string {
	switch v.(type) {
	case *Store[*num, *Equal[*num]]:
		return "num/Equal"
	case *Store[val, *Equal[val]]:
		return "val/Equal"
	case *Store[val, *Held[val]]:
		return "val/Held"
	case *Store[val, Plain[val]]:
		return "val/Plain"
	case *Store[val, Comparator[val]]:
		return "val/iface"
	}
	return "other"
}

func made[T Item[T]]() any { return NewStore[T, *Equal[T]](&Equal[T]{}) }

func main() {
	e := &Equal[*num]{}
	s := NewStore[*num, *Equal[*num]](e)
	out := ""
	for _, n := range []int{1, 5, 1, 9, 5} {
		v, there := s.Put(&num{n})
		out += fmt.Sprint(v.n, there, ";")
	}
	line(1, out, s.cmp.Calls, e.Calls, s.cmp == e, len(s.by))

	sv := NewStore[val, *Equal[val]](&Equal[val]{})
	_, a1 := sv.Put(4)
	_, a2 := sv.Put(4)
	_, a3 := sv.Put(7)
	line(2, a1, a2, a3, sv.cmp.Calls, len(sv.by))

	p1, p2 := viaParam[*num, *Equal[*num]](e, &num{2}, &num{2})
	p3, p4 := viaParam[val, *Equal[val]](sv.cmp, 8, 9)
	hv := &Held[val]{}
	p5, p6 := viaParam[val, *Held[val]](hv, 5, 5)
	p7, p8 := viaParam(hv, 6, 7)
	line(3, p1, p2, p3, p4, p5, p6, p7, p8, hv.n, hv.last, e.Calls)

	g1, g2 := generic(&num{1}, &num{5}, &num{1})
	g3, g4 := generic[val](1, 2, 4, 4)
	g5, g6 := heldGeneric[val](3, 3, 6)
	g7, g8 := heldGeneric(&num{2}, &num{6})
	line(4, g1, g2, g3, g4, g5, g6, g7, g8)

	o := NewOuter[*num]()
	o.Store.Put(&num{7})
	_, there := o.Store.Put(&num{7})
	var same *Store[*num, *Equal[*num]] = o.Store
	ov := NewOuter[val]()
	ov.Store.Put(1)
	line(5, there, o.Own.Calls, same.cmp == &o.Own, ov.Own.Calls, ov.Store.cmp == &ov.Own)

	pr := &Pair[val, *Equal[val], *Held[val]]{a: &Equal[val]{}, b: &Held[val]{}}
	pr.b.Hash1(3)
	b1, b2 := pr.Both(3, 3)
	pq := &Pair[val, *Equal[val], Plain[val]]{a: pr.a}
	b3, b4 := pq.Both(1, 2)
	pn := Pair[*num, *Equal[*num], Comparator[*num]]{a: e, b: e}
	b5, b6 := pn.Both(&num{4}, &num{4})
	line(6, b1, b2, b3, b4, b5, b6, pr.a.Calls, pq.a == pr.a)

	var v any = sv
	_, isSame := v.(*Store[val, *Equal[val]])
	_, isHeld := v.(*Store[val, *Held[val]])
	_, isIface := v.(*Store[val, Comparator[val]])
	line(7, isSame, isHeld, isIface, kind(s), kind(sv), kind(made[val]()), kind(made[*num]()), kind(NewStore[val, *Held[val]](hv)),
		kind(NewStore[val, Plain[val]](Plain[val]{})), kind(NewStore[val, Comparator[val]](hv)), kind(o.Store), kind(o))
	line(8, fmt.Sprintf("%T|%T|%T", s, sv, pr), fmt.Sprintf("%T|%T", o, made[val]()))

	fh := s.cmp.Hash1
	fq := sv.cmp.Equals2
	ms := map[string]*Store[val, *Equal[val]]{"k": sv}
	ls := []*Store[*num, *Equal[*num]]{s, o.Store}
	_, there2 := ms["k"].Put(7)
	_, there3 := ls[1].Put(&num{7})
	line(9, fh(&num{6}), fq(2, 2), there2, there3, ls[0] == s, ms["k"].cmp == sv.cmp, len(ls))

	bx := &box[label, *sized[label]]{"abc", &sized[label]{1}}
	bx.s.extra++
	var vb any = bx
	_, sameB := vb.(*box[label, *sized[label]])
	_, otherB := vb.(*box[label, sizer[label]])
	line(10, bx.total(), measure[label, *sized[label]](bx.s, "x", "yz"), each[label]("p", "q"), sameB, otherB)

	st := struct {
		S *Store[val, *Equal[val]]
		C *Equal[val]
	}{sv, sv.cmp}
	cs := make(chan *Store[val, *Equal[val]], 1)
	cs <- st.S
	got := <-cs
	fn := func(x *Store[val, *Equal[val]], w val) bool { _, t := x.Put(w); return t }
	line(11, got == sv, st.C == got.cmp, fn(got, 99), fn(got, 99), got.cmp.Calls > 0)
}
