package main

import "fmt"

type Box[E any] struct{ V E }

func (b *Box[E]) Set(v E)  { b.V = v }
func (b Box[E]) Get() E    { return b.V }
func (b *Box[E]) Ptr() *E  { return &b.V }

type Stack[E any] struct{ items []E }

func (s *Stack[E]) Push(v E) { s.items = append(s.items, v) }
func (s *Stack[E]) Top() E   { return s.items[len(s.items)-1] }

type Pair[K comparable, V any] struct {
	k K
	v V
}

func MakePair[K comparable, V any](k K, v V) Pair[K, V] { return Pair[K, V]{k, v} }

func Keep[E any](v E) *Box[E] { return &Box[E]{V: v} }

type T struct{ Arr [2]int }

func (t T) Sum() int { return t.Arr[0] + t.Arr[1] }

func main() {
	a := [2]int{1, 2}
	b := Box[[2]int]{}
	b.Set(a)
	a[0] = 9
	got := b.Get()
	got[1] = 8
	fmt.Println(b.V, got)

	st := Stack[[2]int]{}
	st.Push(a)
	a[0] = 5
	top := st.Top()
	top[1] = 7
	fmt.Println(st.items[0], top)

	p := MakePair("x", a)
	a[0] = 3
	fmt.Println(p.v)

	k := Keep(a)
	a[0] = 4
	fmt.Println(k.V)

	t := T{[2]int{1, 2}}
	bt := Box[T]{}
	bt.Set(t)
	t.Arr[0] = 6
	gt := bt.Get()
	gt.Arr[1] = 9
	fmt.Println(bt.V, gt)

	f := t.Sum
	t.Arr[0] = 100
	fmt.Println(f())

	set := b.Set
	set(a)
	a[1] = 77
	fmt.Println(b.V)
}
