package main

import "fmt"

type F float64

func (f F) Get() F { return f }

type B bool

func (b B) Get() B { return b }

type N int

func (n N) Get() N { return n }
func (n *N) Inc() { *n++ }

func main() {
	f := F(1.5)
	ff := f.Get
	f = 2.5
	b := B(true)
	fb := b.Get
	b = false
	fmt.Println(ff(), fb())
	// receiver through a pointer: value method copies *p at bind
	n := N(1)
	p := &n
	fp := p.Get
	*p = 7
	fmt.Println(fp(), n)
	// boxed named int (address taken) then method value
	m := N(10)
	q := &m
	fm := m.Get
	m = 11
	q.Inc()
	fmt.Println(fm(), m)
	// method value stored in a struct field
	type holder struct{ get func() N }
	k := N(20)
	h := holder{get: k.Get}
	k = 21
	fmt.Println(h.get())
	// method value as var decl
	j := N(30)
	var fj = j.Get
	var fj2 func() N = j.Get
	j = 31
	fmt.Println(fj(), fj2())
}
