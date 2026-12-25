package main

import (
	"fmt"

	"example.com/p1/lib"
)

type key struct{ a, b int }

func (k *key) Hash() int          { return k.a }
func (k *key) Equals(o *key) bool { return *k == *o }

type leaf struct{ n int }

func (l leaf) Size() int { return l.n }

type mine[T lib.Item[T]] struct{ seen []T }

func (m *mine[T]) Hash1(o T) int       { m.seen = append(m.seen, o); return o.Hash() }
func (m *mine[T]) Equals2(a, b T) bool { return a.Equals(b) }

type state struct {
	m    *lib.Store[*key, *lib.Equal[*key]]
	inst *lib.Equal[*key]
}

var shared = &lib.Equal[*key]{}

func main() {
	s := lib.NewStore[*key, *lib.Equal[*key]](shared)
	a, had := s.Put(&key{1, 2})
	b, had2 := s.Put(&key{1, 2})
	_, had3 := s.Put(&key{1, 3})
	fmt.Println(a == b, had, had2, had3, s.N, shared.Calls, s.Cmp() == shared)

	st := state{s, shared}
	st.inst.Calls = 0
	st.m.Put(&key{4, 4})
	fmt.Println(shared.Calls, *a)

	w, ok := lib.Made().(*lib.Store[*lib.Word, *lib.Equal[*lib.Word]])
	fmt.Println(ok)
	w.Put(&lib.Word{S: "x"})
	fmt.Println(w.N, w.Cmp().Calls)
	v, ok := lib.MadeVal().(*lib.Store[lib.Val, *lib.Equal[lib.Val]])
	fmt.Println(ok)
	v.Put(lib.Val{N: 3})
	_, had = v.Put(lib.Val{N: 3})
	fmt.Println(v.N, had, v.Cmp().Calls)

	g, ok := lib.Generic(&key{1, 1}, &key{1, 1}).(*lib.Store[*key, *lib.Equal[*key]])
	fmt.Println(ok, g.N)
	g2, ok := lib.Generic(&lib.Word{S: "q"}).(*lib.Store[*lib.Word, *lib.Equal[*lib.Word]])
	fmt.Println(ok, g2.N)

	o := lib.NewOuter[*key]()
	fmt.Println(o.Put(&key{7, 7}), o.Put(&key{7, 7}), o.E.Calls, o.S.Cmp() == &o.E)
	var os *lib.Store[*key, *lib.Equal[*key]] = o.S
	fmt.Println(os.N)

	k := lib.NewStore[*lib.Word, *lib.Keeps[*lib.Word]](&lib.Keeps[*lib.Word]{})
	k.Put(&lib.Word{S: "k"})
	fmt.Println(k.Cmp().Last.S)

	m := lib.NewStore[*key, *mine[*key]](new(mine[*key]))
	m.Put(&key{1, 1})
	m.Put(&key{2, 1})
	fmt.Println(len(m.Cmp().seen), m.Cmp().seen[1].a)

	fmt.Println(lib.Name(lib.Made()), lib.Name(lib.MadeVal()), lib.Name(k), lib.Name(g2), lib.Name(w))
	fmt.Println(lib.Name(s))
	fmt.Printf("%T\n%T\n", m, lib.Made())

	x := &lib.Box[leaf]{leaf{2}}
	y := &lib.Box[*lib.Box[leaf]]{x}
	z := &lib.Box[*lib.Box[*lib.Box[leaf]]]{y}
	fmt.Println(x.Size(), y.Size(), z.Size(), lib.Total(x, x), lib.Total(y), lib.Total(z, z))
	n := lib.Nest[leaf]{H: *y}
	n.H.In.In = leaf{40}
	fmt.Println(y.Size(), n.H.Size())
	var nilStore *lib.Store[*key, *lib.Equal[*key]]
	fmt.Println(nilStore == nil, any(nilStore) != nil)
}
