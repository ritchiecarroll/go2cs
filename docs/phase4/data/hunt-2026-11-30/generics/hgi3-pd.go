package main

import (
	"fmt"
	"sort"
)

type OM[K comparable, V any] struct {
	keys []K
	m    map[K]V
}

func NewOM[K comparable, V any]() *OM[K, V] { return &OM[K, V]{m: map[K]V{}} }

func (o *OM[K, V]) Set(k K, v V) {
	if _, ok := o.m[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.m[k] = v
}

// only one of the two parameters is used by the local type
func (o *OM[K, V]) Vals() []V {
	type box struct{ v V }
	var bs []box
	for _, k := range o.keys {
		bs = append(bs, box{o.m[k]})
	}
	out := make([]V, 0, len(bs))
	for _, b := range bs {
		out = append(out, b.v)
	}
	return out
}

// value receiver, parameters renamed and swapped in spelling
func (o OM[A, B]) First() (A, B, bool) {
	type pair struct {
		b B
		a A
	}
	if len(o.keys) == 0 {
		var z pair
		return z.a, z.b, false
	}
	p := pair{o.m[o.keys[0]], o.keys[0]}
	return p.a, p.b, true
}

// the local type inside a function literal of the method
func (o *OM[K, V]) Each(f func(K, V)) {
	walk := func() {
		type kv struct {
			k K
			v V
		}
		var all []kv
		for _, k := range o.keys {
			all = append(all, kv{k, o.m[k]})
		}
		for _, e := range all {
			f(e.k, e.v)
		}
	}
	walk()
}

// a local type with a method-less named slice and a map over the parameters
func (o *OM[K, V]) Index() map[K]int {
	type row struct {
		k   K
		pos int
		vs  [1]V
	}
	rows := map[K]row{}
	for i, k := range o.keys {
		rows[k] = row{k, i, [1]V{o.m[k]}}
	}
	out := map[K]int{}
	for k, r := range rows {
		out[k] = r.pos
	}
	return out
}

// a local type that uses no parameter stays non-generic
func (o *OM[K, V]) Len() int {
	type counter struct{ n int }
	c := counter{}
	for range o.keys {
		c.n++
	}
	return c.n
}

// the same local name in a method of another generic type and of a plain type
type Set[T comparable] struct{ m map[T]bool }

func (s *Set[T]) Count() int {
	type entry struct{ t T }
	var es []entry
	for t := range s.m {
		es = append(es, entry{t})
	}
	return len(es)
}

func (o *OM[K, V]) Count() int {
	type entry struct {
		k K
		v V
	}
	var es []entry
	for _, k := range o.keys {
		es = append(es, entry{k, o.m[k]})
	}
	return len(es)
}

type Plain struct{ n int }

func (p Plain) Count() int {
	type entry struct{ n int }
	return entry{p.n}.n
}

// an anonymous struct result of a generic FUNCTION beside the method ones
func Zip[K comparable, V any](o *OM[K, V]) []struct {
	K K
	V V
} {
	var out []struct {
		K K
		V V
	}
	for _, k := range o.keys {
		out = append(out, struct {
			K K
			V V
		}{k, o.m[k]})
	}
	return out
}

func main() {
	o := NewOM[string, int]()
	o.Set("a", 1)
	o.Set("b", 2)
	fmt.Println(o.Vals())
	fmt.Println(o.First())
	o.Each(func(k string, v int) { fmt.Println(k, v) })
	idx := o.Index()
	ks := make([]string, 0, len(idx))
	for k := range idx {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	fmt.Println(ks, idx["b"], o.Len(), o.Count())
	s := &Set[int]{m: map[int]bool{1: true, 2: true, 3: true}}
	fmt.Println(s.Count(), Plain{4}.Count(), Zip(o))
}
