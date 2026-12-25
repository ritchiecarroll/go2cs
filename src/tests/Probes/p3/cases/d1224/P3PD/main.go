package main

import (
	"fmt"

	"P3PD/lib"
)

type val int

func (v val) Hash() int         { return int(v) % 3 }
func (v val) Equals(o val) bool { return v == o }

type Equal[T lib.Item[T]] struct{ Calls int }

func (e *Equal[T]) Hash1(o T) int       { e.Calls++; return o.Hash() }
func (e *Equal[T]) Equals2(a, b T) bool { e.Calls++; return a.Equals(b) }

// A plain interface one instantiation satisfies.
type valHasher interface{ Hash1(o val) int }
type keyHasher interface {
	Hash1(o lib.Key) int
	Equals2(a, b lib.Key) bool
}

// Embedded, by value and by pointer.
type wrap struct {
	Equal[val]
	name string
}
type wrapPtr struct{ *lib.Equal[lib.Key] }

// A generic struct that holds one.
type table[T lib.Item[T]] struct {
	eq   Equal[T]
	peq  *lib.Equal[T]
	rows []T
}

func (t *table[T]) add(v T) bool {
	h := t.eq.Hash1(v) + t.peq.Hash1(v)
	for _, r := range t.rows {
		if t.eq.Equals2(r, v) {
			return false
		}
	}
	t.rows = append(t.rows, v)
	return h >= 0
}

func keep[X any](x X) X            { return x }
func count[X any](xs ...X) int     { return len(xs) }
func line(n int, vs ...any)        { fmt.Println(append([]any{n}, vs...)...) }
func hashAll(h valHasher) int      { return h.Hash1(4) + h.Hash1(5) }
func both(k keyHasher) (int, bool) { return k.Hash1(7), k.Equals2(7, 7) }

func main() {
	e := &Equal[val]{}
	a1 := hashAll(e)
	line(1, a1, e.Calls)

	le := lib.New[lib.Key]()
	b1, b2 := both(le)
	b3, b4 := both(lib.Plain[lib.Key]{})
	line(2, b1, b2, b3, b4, le.Calls, lib.Use(le, 1, 2, 3), le.Calls)

	lv := &lib.Equal[val]{}
	c1 := lib.Use(lv, 4, 5)
	var vh valHasher = lv
	c2 := vh.Hash1(8)
	vh = lib.Plain[val]{}
	line(3, c1, c2, vh.Hash1(8), lv.Calls)

	w := wrap{name: "w"}
	d1 := w.Hash1(7)
	d2 := w.Equals2(1, 1)
	wp := wrapPtr{le}
	d3 := wp.Hash1(9)
	var kh keyHasher = wp
	d4, d5 := both(kh)
	var wh valHasher = &w
	d6 := wh.Hash1(2)
	line(4, d1, d2, w.Calls, d3, d4, d5, d6, w.Equal.Calls, wp.Calls)

	t := &table[val]{peq: lv}
	f1, f2, f3 := t.add(3), t.add(3), t.add(4)
	tk := table[lib.Key]{peq: le}
	f4 := tk.add(6)
	line(5, f1, f2, f3, f4, len(t.rows), t.eq.Calls, lv.Calls, tk.eq.Calls)

	k := keep(e)
	kv := keep(*e)
	kv.Hash1(1)
	n := count(e, k, &kv)
	var x any = lv
	_, isV := x.(valHasher)
	_, isK := x.(keyHasher)
	_, isE := x.(*lib.Equal[val])
	_, isM := x.(*Equal[val])
	line(6, k == e, kv.Calls, e.Calls, n, isV, isK, isE, isM, fmt.Sprintf("%T %T %T", e, lv, lib.Plain[val]{}))

	m := map[valHasher]string{e: "main", lv: "lib", lib.Plain[val]{}: "plain"}
	fn := lv.Equals2
	fe := (*Equal[val]).Hash1
	ch := make(chan *lib.Equal[lib.Key], 1)
	ch <- le
	got := <-ch
	line(7, len(m), m[e], m[lv], m[lib.Plain[val]{}], fn(2, 2), fe(e, 5), got == le, got.Hash1(8))
}
