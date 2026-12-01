package main

import "fmt"

type NA [2]int

type S struct {
	Arr [2]int
	N   int
}

type F interface{ First() int }

func (s S) First() int { return s.Arr[0] }
func (s S) Mut()       { s.Arr[0] = 99 }
func (a NA) First() int { return a[0] }

type T struct {
	f   F
	arr [2]int
	s   S
}

type Box[E any] struct{ V E }

func (b *Box[E]) Set(v E) { b.V = v }
func (b Box[E]) Get() E   { return b.V }

func retF(t *T) F { return t.s }

func mod(a [2]int)  { a[0] = 99 }
func modS(s S)      { s.Arr[0] = 99 }

func ifaces() {
	s := S{Arr: [2]int{1, 2}}
	var f F
	f = s
	s.Arr[0] = 9
	t := T{f: s}
	s.Arr[0] = 8
	fs := []F{}
	fs = append(fs, s)
	s.Arr[0] = 7
	mf := map[string]F{}
	mf["k"] = s
	s.Arr[0] = 6
	ch := make(chan F, 1)
	ch <- s
	s.Arr[0] = 5
	g := F(s)
	s.Arr[0] = 4
	e := any(s)
	s.Arr[0] = 3
	fmt.Println(f.First(), t.f.First(), fs[0].First(), mf["k"].First(), (<-ch).First(), g.First(), e.(S).Arr[0])
	t.s = S{Arr: [2]int{1, 2}}
	r := retF(&t)
	t.s.Arr[0] = 2
	fmt.Println(r.First())
	ml := map[string]any{"k": s}
	sl := []any{s}
	s.Arr[0] = 1
	fmt.Println(ml["k"].(S).Arr[0], sl[0].(S).Arr[0])
}

func literals() {
	a := [2]int{1, 2}
	s := S{Arr: a}
	a[0] = 9
	t := T{arr: a, s: s}
	a[0] = 8
	s.Arr[1] = 7
	aa := [2][2]int{a, a}
	a[0] = 6
	sa := [][2]int{a}
	ma := map[string][2]int{"k": a}
	a[0] = 5
	ss := []S{s}
	s.Arr[0] = 4
	na := NA(a)
	na[0] = 3
	back := [2]int(na)
	back[1] = 2
	fmt.Println(s, t.arr, t.s, aa, sa, ma, ss, na, back, a)
	p := &t
	p.arr = a
	a[0] = 1
	*(&t.s) = s
	s.Arr[0] = 0
	fmt.Println(t.arr, t.s)
}

func calls() {
	a := [2]int{1, 2}
	s := S{Arr: a}
	mod(a)
	modS(s)
	s.Mut()
	fl := func(x [2]int, y S) { x[0] = 99; y.Arr[0] = 99 }
	fl(a, s)
	func(x [2]int) { x[1] = 99 }(a)
	var f F = s
	f.(S).Mut()
	b := Box[[2]int]{}
	b.Set(a)
	a[0] = 9
	got := b.Get()
	got[1] = 8
	bs := Box[S]{V: s}
	s.Arr[0] = 7
	c := bs
	c.V.Arr[1] = 6
	fmt.Println(a, s, b.V, got, bs, c)
	done := make(chan bool)
	go func(x [2]int) { x[0] = 99; done <- true }(a)
	<-done
	defer func(x [2]int, y S) { fmt.Println("deferred", x, y) }(a, s)
	a[1] = 5
	s.N = 5
	s.Arr[1] = 5
	sel := make(chan [2]int, 1)
	select {
	case sel <- a:
	}
	a[0] = 4
	fmt.Println(<-sel, a)
}

func main() {
	ifaces()
	literals()
	calls()
}
