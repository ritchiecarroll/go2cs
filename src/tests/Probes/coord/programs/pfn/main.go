package main

import "fmt"

type F func(int) int

func (*F) Len() int { return 3 }

func (_ *F) Blank(a int) int { return a }

func (f *F) Set(g F) { *f = g }

func (F) Val() string { return "val" }

type G[E any] func(E) E

func (*G[E]) Zero() (e E) { return }

func (*G[_]) Name() string { return "G" }

type lener interface{ Len() int }

type all interface {
	Len() int
	Blank(int) int
	Set(F)
	Val() string
}

type S struct{ F }

type P struct{ *F }

type C chan F

func (*C) Len() int { return 5 }

func main() {
	var f F = func(a int) int { return a + 1 }
	fmt.Println(f.Len(), f.Blank(4), f.Val())
	p := &f
	fmt.Println(p.Len(), p.Blank(5), p.Val())
	var l lener = &f
	fmt.Println(l.Len())
	var a all = p
	a.Set(func(a int) int { return a * 2 })
	fmt.Println(a.Len(), a.Blank(1), a.Val(), f(21))
	g := G[string](nil)
	fmt.Printf("%q %s\n", g.Zero(), g.Name())
	s := S{f}
	fmt.Println(s.Len(), s.Blank(6))
	q := P{&f}
	fmt.Println(q.Len(), q.Blank(7))
	m := f.Len
	n := (*F).Blank
	fmt.Println(m(), n(&f, 8))
	var np *F
	fmt.Println(np.Len(), np.Blank(9))
	defer f.Len()
	defer func() { fmt.Println("deferred", f.Len()) }()
	x, ok := any(&f).(lener)
	fmt.Println(x.Len(), ok)
	_, ok = any(f).(lener)
	fmt.Println(ok)
	c := C(nil)
	fmt.Println(c.Len(), any(&c).(lener).Len())
	fs := []F{f}
	fmt.Println(fs[0].Len(), fs[0].Blank(2))
}
