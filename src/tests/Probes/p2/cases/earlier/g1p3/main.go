package main

import "fmt"

func Keep[T any](v T) *T { return &v }

type Box[E any] struct{ V E }

func (b *Box[E]) Set(v E) { b.V = v }
func (b *Box[E]) Get() E  { return b.V }

type Stack[E any] struct{ items []E }

func (s *Stack[E]) Push(v E) { s.items = append(s.items, v) }
func (s *Stack[E]) Top() E   { return s.items[len(s.items)-1] }

type Wrap[E any] struct{ V E }

func Hold[E any](p Wrap[E]) *Wrap[E] { return &p }

type SA struct{ A [2]int }

func Conv[T any](x T) any { return any(x) }

func main() {
	a := [2]int{1, 2}
	k := Keep[[2]int](a)
	kf := Keep[[2]int]
	k2 := kf(a)
	a[0] = 7
	fmt.Println("explicit inst:", *k, *k2)

	a = [2]int{1, 2}
	b := Box[[2]int]{}
	b.Set(a)
	a[0] = 9
	got := b.Get()
	got[1] = 8
	fmt.Println("box:", b.V, got)

	st := &Stack[[2]int]{}
	a = [2]int{9, 2}
	st.Push(a)
	a[0] = 5
	top := st.Top()
	top[1] = 7
	fmt.Println("stack:", st.items[0], top)

	bs := Box[SA]{}
	s := SA{[2]int{1, 2}}
	bs.Set(s)
	s.A[0] = 6
	g2 := bs.Get()
	g2.A[1] = 9
	fmt.Println("box struct:", bs.V, g2)

	w := Wrap[[2]int]{[2]int{1, 2}}
	h := Hold(w)
	w.V[0] = 9
	fmt.Println("hold:", h.V)

	c := [2]int{1, 2}
	x := Conv(c)
	c[0] = 4
	fmt.Println("conv:", x)
}
