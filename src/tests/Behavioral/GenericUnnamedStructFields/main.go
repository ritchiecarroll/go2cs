// A generic struct whose field is written with an unnamed struct type that names the type parameters. Go gives each
// instantiation its own field type; C# has no unnamed struct, so the field's struct is a type of its own, generic over
// the parameters it names.
package main

import (
	"fmt"
	"sort"

	"GenericUnnamedStructFields/tablelib"
)

// newQueue is written above the type it fills.
func newQueue[T any](first T) *Queue[T] {
	q := &Queue[T]{}
	q.items = append(q.items, struct {
		v  T
		at int
	}{first, 1})
	return q
}

type Queue[T any] struct {
	items []struct {
		v  T
		at int
	}
	last struct{ v T }
}

func (q *Queue[T]) Push(v T) {
	q.items = append(q.items, struct {
		v  T
		at int
	}{v, len(q.items) + 1})
	q.last.v = v
	q.last = struct{ v T }{v}
}

func (q *Queue[T]) Each(f func(v T, at int)) {
	for _, it := range q.items {
		f(it.v, it.at)
	}
}

type Cache[K comparable, V any] struct {
	entries map[K]struct {
		v    V
		hits int
	}
	head *struct {
		k K
		v V
	}
	pair [2]struct{ v V }
	deep struct {
		n     int
		inner struct{ k K }
	}
	plain struct{ n int }
}

func (c *Cache[K, V]) Put(k K, v V) {
	if c.entries == nil {
		c.entries = make(map[K]struct {
			v    V
			hits int
		})
	}

	e := c.entries[k]
	e.v = v
	e.hits++
	c.entries[k] = e
	c.head = &struct {
		k K
		v V
	}{k, v}
	c.pair[1].v = v
	c.deep.inner.k = k
	c.deep.n++
	c.plain.n += 2
}

func (c *Cache[K, V]) Get(k K) (V, int, bool) {
	e, ok := c.entries[k]
	return e.v, e.hits, ok
}

// Holder's type parameter comes from the enclosing declaration and stands in one field only.
type Holder[A, B any] struct {
	F struct{ X B }
	G A
}

func swap[T any](h *Holder[string, T], x T) T {
	old := h.F
	h.F.X = x
	return old.X
}

type Pair[K comparable, V any] struct {
	E []struct {
		K K
		V V
	}
	S   struct{ s Set[K] }
	fn  struct{ f func(V) K }
	arr struct{ a [3]V }
}

type Set[K comparable] map[K]bool

// Swapped names the same struct with its parameters declared the other way round.
type Swapped[V any, K comparable] struct {
	E struct {
		K K
		V V
	}
}

type Num interface{ ~int | ~float64 }

type Stat[N Num] struct {
	acc struct {
		sum N
		n   int
	}
}

func (s *Stat[N]) Add(v N) { s.acc.sum += v; s.acc.n++ }

// The receiver names the parameters differently from the declaration.
func (p *Pair[A, B]) Put(k A, v B) {
	p.E = append(p.E, struct {
		K A
		V B
	}{k, v})
	if p.S.s == nil {
		p.S.s = Set[A]{}
	}
	p.S.s[k] = true
	p.arr.a[1] = v
	p.fn.f = func(B) A { return k }
	first := p.E[0]
	first.V = v
	var z struct {
		K A
		V B
	}
	z = first
	_ = z
}

func (p *Pair[K, V]) sorted(less func(a, b K) bool) []struct {
	K K
	V V
} {
	out := make([]struct {
		K K
		V V
	}, len(p.E))
	copy(out, p.E)
	sort.Slice(out, func(i, j int) bool { return less(out[i].K, out[j].K) })
	return out
}

func (s *Swapped[V, K]) Set(k K, v V) {
	s.E = struct {
		K K
		V V
	}{k, v}
}

// link writes the struct again, for a pointer to the promoted field.
func (o *outer[T]) link(x T) {
	o.m = map[string]*struct{ X T }{"new": {X: x}, "own": &o.F}
}

type inner[T any] struct{ F struct{ X T } }

type outer[T any] struct {
	inner[T]
	m map[string]*struct{ X T }
}

func pairs() {
	p := paired(1, "one")
	fmt.Println(len(p.E), p.E[0].K, p.E[0].V)
	q := &Pair[string, int]{}
	q.Put("b", 2)
	q.Put("a", 1)
	for _, e := range q.sorted(func(a, b string) bool { return a < b }) {
		fmt.Println(e.K, e.V)
	}
	arr := q.arr
	arr.a[1] = 7
	fmt.Println(q.S.s["b"], q.fn.f(0), q.arr.a, arr.a)
	var s Swapped[int, string]
	s.Set("k", 3)
	s.E.V++
	fmt.Println(s.E.K, s.E.V, s.E == q.E[1])

	var st Stat[float64]
	st.Add(1.5)
	st.Add(2)
	fmt.Println(st.acc.sum, st.acc.n)

	var o outer[int]
	o.F.X = 4
	o.link(5)
	o.F.X++
	fmt.Println(o.m["new"].X, o.m["own"].X)

	var t tablelib.Table[string, int]
	t.Add("x", 1)
	t.Add("y", 2)
	for _, r := range t.Rows {
		fmt.Println(r.Key, r.Val)
	}
	fmt.Println(t.Last.Val, t.Rows[1].Key)
	lp := &t.Last
	lp.Val = 9
	fmt.Println(t.Last.Val)
}

func plain(e struct{ X int }) int { return e.X }

func through[T any](f struct{ X T }) struct{ X T } { return f }

// closed writes the struct with the instantiation's own types.
func closed() {
	var h Holder[string, int]
	h.F = struct{ X int }{3}
	g := func() struct{ X int } { return h.F }
	fmt.Println(plain(h.F), through(h.F).X, g().X)

	var a any = h.F
	_, ok := a.(struct{ X int })
	fmt.Println(ok)
}

func main() {
	q := newQueue("a")
	q.Push("b")
	q.Each(func(v string, at int) { fmt.Println(v, at) })
	fmt.Println(q.last.v, len(q.items), q.items[1].v)

	var c Cache[string, int]
	c.Put("x", 1)
	c.Put("x", 5)
	fmt.Println(c.Get("x"))
	fmt.Println(c.Get("y"))
	fmt.Println(c.head.k, c.head.v, c.pair[0].v, c.pair[1].v, c.deep.inner.k, c.deep.n, c.plain.n)

	var h Holder[string, int]
	h.F.X = 3
	h.G = "g"
	f := h.F
	f.X = 9
	fmt.Println(swap(&h, 4), h.F.X, f.X, h.G)

	p := &h.F
	p.X = 11
	fmt.Println(h.F.X, h.F == f)
	fmt.Printf("%v %+v\n", h, h)
	pairs()
	closed()
}
