// A pointer to a generic type as the type argument: one witness, generic over the element, serves every instantiation.
package main

import (
	"cmp"
	"fmt"
)

type sizer interface{ Len() int }

type rack[T sizer] struct{ items []T }

func (r *rack[T]) total() int {
	n := 0

	for _, item := range r.items {
		n += item.Len()
	}

	return n
}

type box[T any] struct{ vals []T }

func (b *box[T]) Len() int { return len(b.vals) }

type sorted[T cmp.Ordered] struct{ vals []T }

func (s *sorted[T]) Len() int { return len(s.vals) }

type named[T fmt.Stringer] struct{ val T }

func (n *named[T]) Len() int { return len(n.val.String()) }

type sizedOf[T interface{ Size() int }] struct{ val T }

func (s *sizedOf[T]) Len() int { return s.val.Size() }

type city struct{ name string }

func (c city) String() string { return c.name }
func (c city) Size() int      { return len(c.name) * 2 }

type store[K comparable, V any] interface {
	Get(K) V
	Put(K, V)
}

type cache[V any] struct{ m map[string]V }

func (c *cache[V]) Get(k string) V    { return c.m[k] }
func (c *cache[V]) Put(k string, v V) { c.m[k] = v }

type layered[K comparable, V any, S store[K, V]] struct{ upper, lower S }

func (l *layered[K, V, S]) move(k K) V {
	v := l.lower.Get(k)
	l.upper.Put(k, v)

	return l.upper.Get(k)
}

func rackOf[T any](vals ...T) *rack[*box[T]] {
	return &rack[*box[T]]{items: []*box[T]{{vals: vals}, {vals: vals}}}
}

type setter[T any] interface {
	*T
	Set(string)
}

type ref[V any] struct {
	name string
	val  V
}

func (r *ref[V]) Set(s string) { r.name = s }

type filler[T any, P setter[T]] struct{ out []T }

func (f *filler[T, P]) add(s string) {
	var t T
	P(&t).Set(s)
	f.out = append(f.out, t)
}

func genericElements() {
	a := &rack[*box[int]]{items: []*box[int]{{vals: []int{1, 2, 3}}, {vals: []int{4}}}}
	b := rack[*box[string]]{items: []*box[string]{{vals: []string{"x"}}}}
	fmt.Println(a.total(), b.total(), rackOf("p", "q").total())

	c := rack[*sorted[float64]]{items: []*sorted[float64]{{vals: []float64{1, 2}}}}
	d := rack[*named[city]]{items: []*named[city]{{val: city{"Rome"}}}}
	e := rack[*sizedOf[city]]{items: []*sizedOf[city]{{val: city{"Oslo"}}}}
	fmt.Println(c.total(), d.total(), e.total())

	up, low := &cache[int]{m: map[string]int{}}, &cache[int]{m: map[string]int{"k": 7}}
	l := layered[string, int, *cache[int]]{upper: up, lower: low}
	fmt.Println(l.move("k"), up.m)

	f := &filler[ref[int], *ref[int]]{}
	f.add("one")
	f.add("two")
	fmt.Println(f.out)
	fmt.Printf("%T %T\n", a, c)
}
