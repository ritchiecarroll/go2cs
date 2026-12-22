package main

import (
	"fmt"
	"sync"
	"time"

	"ForeignGenericInstantiations/lib"
)

type counter struct{ n int }

func (c *counter) Add(n int) int { c.n += n; return c.n }

func (c counter) Get() int { return c.n }

type gbase[T comparable] struct {
	counter
	tag T
}

// Get is gbase's own, so gdefined has counter's.
func (g gbase[T]) Get() int { return -1 }

type gdefined[T comparable] gbase[T]

func (g *gdefined[T]) Tagged(t T) (bool, int) { return g.tag == t, g.Add(1) }

type getter interface {
	Get() int
	Add(int) int
}

func use[T comparable](g *gdefined[T], t T) (bool, int) {
	var i getter = g
	i.Add(10)
	f := g.Add
	f(100)
	defer g.Add(1000)
	return g.Tagged(t)
}

// labels takes a constraint with a method; tagged is defined over it, and wrapped embeds an instantiation of tagged.
type labels[T fmt.Stringer] struct {
	*counter
	sync.RWMutex
	item T
}

func (l labels[T]) Item() string { return l.item.String() }

type tagged[T fmt.Stringer] labels[T]

func (t *tagged[T]) Text() string { return t.item.String() }

type wrapped struct{ tagged[time.Month] }

// phantom does not use its parameter, and chain is defined over a defined type.
type plain struct{ counter }

type phantom[T any] plain

type chain[K comparable, T any] cache[K, map[K]T]

type chained[T any] chain[string, T]

func total[T interface {
	*E
	getter
}, E any](n int) int {
	var e E
	T(&e).Add(n)
	return T(&e).Get()
}

func definedTypes() {
	var g gdefined[string]
	var h gdefined[float64]
	g.tag = "t"
	add, get := g.Add, g.Get
	add(1)
	(&g).Add(1)
	fmt.Println(add(1), get(), g.Get(), gbase[string](g).Get(), gdefined[string].Get(g), (*gdefined[string]).Add(&g, 5))
	fmt.Println(use(&g, "t"))
	fmt.Println(use(&h, 1.5))
	var any1 any = &g
	i, ok := any1.(getter)
	fmt.Println(ok, i.Get(), h.Get())
	_, ok = any(g).(getter)
	fmt.Println(ok)

	t := tagged[time.Month]{counter: &counter{5}, item: time.May}
	i = t
	i.Add(2)
	var l sync.Locker = &t
	l.Lock()
	fmt.Println(t.TryRLock(), t.Get(), t.Text(), t.counter.n)
	l.Unlock()
	w := wrapped{t}
	i = &w
	fmt.Println(w.Get(), i.Add(3), w.Text(), w.TryLock(), labels[time.Month](w.tagged).Item())

	var p phantom[int]
	p.Add(3)
	i = &p
	fmt.Println(i.Get(), total[*phantom[bool]](4), total[*gdefined[int]](5))
	var c chained[int]
	locked(&c, func() { c.items = map[string]map[string]int{"a": {"b": 1}} })
	fmt.Println(c.items, c.TryLock())

	o := lib.NewDefined("tag")
	o.Set("lib")
	n := nexter(o)
	set := o.Set
	set(o.Value() + "!")
	fmt.Println(n.Next(), n.Next(), o.Value(), o.Tag)
}
