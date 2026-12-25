package main

import "fmt"

type Box[T any] struct{ V T }

func (b *Box[T]) Ptr() *T { return &b.V }

type St struct {
	n int
	a [2]int
}

func addr[T any](p *T) *T { return p }

func na[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	p := new(T)
	*p = *b.Ptr()
	mut(&b.V)
	return *p
}

func nb[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	p := new(T)
	*p = *addr(&b.V)
	mut(&b.V)
	return *p
}

func nc[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	p := new(T)
	*p = b.V
	mut(&b.V)
	return *p
}

func nd[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	x := *b.Ptr()
	mut(&b.V)
	return x
}

func ne[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	var x T
	x = *b.Ptr()
	mut(&b.V)
	return x
}

func nf[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	p := new(T)
	q := &b.V
	*p = *q
	mut(q)
	return *p
}

func ng[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	s := make([]T, 1)
	s[0] = *b.Ptr()
	mut(&b.V)
	return s[0]
}

func nh[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	s := []T{*b.Ptr()}
	mut(&b.V)
	return s[0]
}

func ni[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	m := map[string]T{}
	m["a"] = *b.Ptr()
	mut(&b.V)
	return m["a"]
}

func nj[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	c := Box[T]{*b.Ptr()}
	mut(&b.V)
	return c.V
}

func nk[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	c := make(chan T, 1)
	c <- *b.Ptr()
	mut(&b.V)
	return <-c
}

func nl[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	x := any(*b.Ptr())
	mut(&b.V)
	return x.(T)
}

func nm[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	f := func(x T) T { mut(&b.V); return x }
	return f(*b.Ptr())
}

func nn[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	r := func() T { defer mut(&b.V); return *b.Ptr() }()
	return r
}

func no[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	x, y := *b.Ptr(), 1
	mut(&b.V)
	_ = y
	return x
}

func np[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	s := append([]T{}, *b.Ptr())
	mut(&b.V)
	return s[0]
}

func nq[T any](v T, mut func(*T)) T {
	b := &Box[T]{v}
	a := [2]T{*b.Ptr()}
	mut(&b.V)
	return a[0]
}

func main() {
	fmt.Println("na", na([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), na(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), na(3, func(p *int) { *p = 9 }))
	fmt.Println("nb", nb([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nb(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nb(3, func(p *int) { *p = 9 }))
	fmt.Println("nc", nc([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nc(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nc(3, func(p *int) { *p = 9 }))
	fmt.Println("nd", nd([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nd(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nd(3, func(p *int) { *p = 9 }))
	fmt.Println("ne", ne([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), ne(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), ne(3, func(p *int) { *p = 9 }))
	fmt.Println("nf", nf([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nf(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nf(3, func(p *int) { *p = 9 }))
	fmt.Println("ng", ng([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), ng(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), ng(3, func(p *int) { *p = 9 }))
	fmt.Println("nh", nh([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nh(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nh(3, func(p *int) { *p = 9 }))
	fmt.Println("ni", ni([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), ni(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), ni(3, func(p *int) { *p = 9 }))
	fmt.Println("nj", nj([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nj(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nj(3, func(p *int) { *p = 9 }))
	fmt.Println("nk", nk([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nk(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nk(3, func(p *int) { *p = 9 }))
	fmt.Println("nl", nl([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nl(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nl(3, func(p *int) { *p = 9 }))
	fmt.Println("nm", nm([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nm(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nm(3, func(p *int) { *p = 9 }))
	fmt.Println("nn", nn([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nn(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nn(3, func(p *int) { *p = 9 }))
	fmt.Println("no", no([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), no(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), no(3, func(p *int) { *p = 9 }))
	fmt.Println("np", np([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), np(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), np(3, func(p *int) { *p = 9 }))
	fmt.Println("nq", nq([2]int{1, 2}, func(p *[2]int) { p[0] = 9 }), nq(St{1, [2]int{1, 2}}, func(p *St) { p.a[1] = 9 }), nq(3, func(p *int) { *p = 9 }))
}
