// Program ForeignGenericInstantiations converts several instantiations of another package's generic structs to one
// interface: each instantiation has methods of its own, whether the struct declares them or an embedded type has them.
package main

import (
	"fmt"
	"sync"
	"time"

	"ForeignGenericInstantiations/lib"
)

// cache and what it defines are this package's own, over a third package's methods.
type cache[K comparable, V any] struct {
	sync.Mutex
	items map[K]V
}

type definedG[V any] cache[int, V]

type defined cache[int, string]

func with[L sync.Locker](l L, f func()) {
	l.Lock()
	f()
	l.Unlock()
}

type nexter interface{ Next() int }

func locked(l sync.Locker, f func()) {
	l.Lock()
	defer l.Unlock()
	f()
}

func next(ns ...nexter) {
	for _, n := range ns {
		fmt.Print(n.Next(), n.Next(), " ")
	}
	fmt.Println()
}

func main() {
	var a lib.Guarded[string, int]
	var b lib.Guarded[string, int64]
	var la, lb sync.Locker = &a, &b
	locked(la, func() { a.Items = map[string]int{"a": 1} })
	locked(lb, func() { b.Items = map[string]int64{"b": 2} })
	fmt.Println(a.TryLock(), b.TryLock(), la == lb, len(a.Items), len(b.Items))
	a.Unlock()
	b.Unlock()

	var s, t fmt.Stringer = lib.Stamp[int]{Duration: time.Second}, lib.Stamp[string]{Duration: time.Minute}
	fmt.Println(s.String(), t.String(), s == t)
	ps := &lib.Stamp[int]{Duration: time.Hour}
	s, t = ps, &lib.Stamp[bool]{Duration: 2 * time.Hour}
	fmt.Println(s, t)
	if got, ok := s.(*lib.Stamp[int]); ok {
		fmt.Println("same", got == ps)
	}
	_, ok := t.(*lib.Stamp[int])
	fmt.Println("other", ok)

	next(&lib.Named[int]{}, &lib.Named[string]{}, &lib.Own[int]{}, &lib.Own[string]{})

	var d definedG[int]
	d.Lock()
	d.items = map[int]int{1: 2}
	d.Unlock()
	locked(&d, func() { d.items[2] = 3 })
	var e defined
	e.Lock()
	e.Unlock()
	locked(&e, func() { e.items = map[int]string{1: "x"} })
	fmt.Println("defined", len(d.items), len(e.items))

	c := &cache[string, int]{}
	with(c, func() { c.items = map[string]int{"c": 3} })
	with(&a, func() { a.Items["b"] = 4 })
	with(&b, func() { b.Items["b"] = 4 })
	with(&d, func() { d.items[3] = 4 })
	with(&e, func() { e.items[2] = "y" })
	fmt.Println("with", c.items, a.Items, b.Items, d.items, e.items)

	definedTypes()
}
