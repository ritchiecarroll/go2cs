package main

import "fmt"

type Setter[T any] interface {
	*T
	Set(string)
}

type SetGetter[T any] interface {
	*T
	Set(string)
	Get() string
}

type Mode struct{ s string }

func (m *Mode) Set(s string) { m.s = s }
func (m Mode) Get() string   { return "mode:" + m.s }

type Num int

func (n *Num) Set(s string) { *n = Num(len(s)) }
func (n *Num) Get() string  { return fmt.Sprint(int(*n)) }

type base struct{ s string }

func (b *base) Set(s string) { b.s = "base:" + s }

type Outer struct {
	base
	k int
}

func (o Outer) Get() string { return o.s }

// a: forwarding PT to a function with the same constraint
func set[T any, PT SetGetter[T]](p PT, s string) { p.Set(s) }

func both[T any, PT SetGetter[T]](s string) string {
	var v T
	p := PT(&v)
	set[T, PT](p, s)
	set(p, s+"!")
	return p.Get()
}

// b: the zero PT, nil comparison, equality of two PT values
func zero[T any, PT Setter[T]](v *T) (bool, bool, bool) {
	var p PT
	q := PT(v)
	r := PT(v)
	return p == nil, q == nil, q == r
}

// c: recursion and a closure and a goroutine through PT
func rec[T any, PT SetGetter[T]](n int, p PT) string {
	if n == 0 {
		return p.Get()
	}
	p.Set(fmt.Sprint("n", n))
	f := func() string { return rec[T, PT](n-1, p) }
	return f()
}

func spawn[T any, PT SetGetter[T]]() string {
	var v T
	done := make(chan bool)
	go func() { PT(&v).Set("go"); done <- true }()
	<-done
	go PT(&v).Set("go2")
	return fmt.Sprint(len(done))
}

// d: PT in containers, as a result, through any and back
func keep[T any, PT SetGetter[T]](vs []T) (PT, string) {
	ps := make([]PT, 0, len(vs))
	m := map[PT]int{}
	for i := range vs {
		p := PT(&vs[i])
		ps = append(ps, p)
		m[p] = i
	}
	for _, p := range ps {
		p.Set(fmt.Sprint("i", m[p]))
	}
	var x any = ps[0]
	back := x.(PT)
	_, isT := x.(*T)
	return back, fmt.Sprintf("%T %v %s", x, isT, back.Get())
}

// e: a generic type with a method that returns PT, and a method value of the generic function
type Pool[T any, PT SetGetter[T]] struct{ items []T }

func (p *Pool[T, PT]) Next(s string) PT {
	p.items = append(p.items, *new(T))
	q := PT(&p.items[len(p.items)-1])
	q.Set(s)
	return q
}

func main() {
	fmt.Println(both[Mode]("a"), both[Num]("abc"), both[Outer]("o"))
	var m Mode
	fmt.Println(zero[Mode](&m))
	fmt.Println(rec[Mode, *Mode](2, &m), m.s)
	n := Num(0)
	fmt.Println(rec(1, &n), int(n))
	spawn[Mode]()
	p, s := keep([]Mode{{}, {}})
	fmt.Println(p.Get(), s)
	var pool Pool[Num, *Num]
	q := pool.Next("four")
	fmt.Println(int(*q), len(pool.items))
	f := both[Mode]
	fmt.Println(f("fv"))
}
