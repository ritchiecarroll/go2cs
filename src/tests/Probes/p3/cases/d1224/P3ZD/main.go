package main

import "fmt"

type inner struct {
	X [2]int
	N int
}

type deep struct {
	System    inner
	Microsoft *inner
	Go        [2]inner
}

type emb struct {
	inner
	System int
}

type key struct{ System, Microsoft int }

type named interface{ System() string }

type impl struct{ s string }

func (i impl) System() string { return "method " + i.s }

type holder struct{ named }

type ptr struct{ n int }

func (p *ptr) System() int                   { p.n++; return p.n }
func (p *ptr) Microsoft(f func(int) int) int { return f(p.n) }

type both struct {
	*ptr
	Microsoft func(int) int
}

type list []key

func (l list) System() string { return fmt.Sprint("list ", len(l)) }

type num int

func (n num) System() string     { return fmt.Sprint("num ", int(n)) }
func (n *num) Microsoft() string { *n++; return fmt.Sprint("ptr num ", int(*n)) }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func call[T interface{ System() string }](v T) string { return v.System() }

func sysOf[T any, P interface {
	*T
	Microsoft() string
}](v T) string {
	return P(&v).Microsoft()
}

func main() {
	d := deep{System: inner{X: [2]int{1, 2}, N: 3}, Microsoft: &inner{N: 4}}
	e := d
	e.System.X[0] = 9
	e.Go[1].X[1] = 8
	e.Microsoft.N++
	line(1, d.System, e.System, d.Go, e.Go, d.Microsoft.N, d == e, d.System == e.System, d.Microsoft == e.Microsoft)
	line(2, fmt.Sprintf("%+v", d.System), fmt.Sprintf("%+v", key{1, 2}), fmt.Sprintf("%v %T", e.Go, e))

	m := map[key]int{{1, 2}: 3, {System: 4}: 5}
	md := map[deep]string{d: "d"}
	k := key{System: 1, Microsoft: 2}
	line(3, m[k], m[key{4, 0}], len(m), md[d], md[e], k == key{1, 2})

	em := emb{inner: inner{N: 7}, System: 8}
	em2 := em
	em2.X[1] = 5
	em2.System++
	line(4, em.System, em.N, em.X, em2.System, em2.X, em == em2)

	h := holder{impl{"h"}}
	var n named = h
	fn := n.System
	line(5, h.System(), n.System(), fn(), call(h), call(impl{"g"}), call(num(3)), call(list{k}))

	p := &ptr{}
	mv := p.System
	me := (*ptr).System
	s1, s2, s3 := p.System(), mv(), me(p)
	s4 := p.Microsoft(func(v int) int { return v * 10 })
	line(6, s1, s2, s3, s4, p.n)

	b := both{ptr: &ptr{n: 5}, Microsoft: func(v int) int { return -v }}
	b1 := b.System()
	line(7, b1, b.Microsoft(2), b.ptr.Microsoft(b.Microsoft), b.n)

	x := num(1)
	x1 := x.System()
	x2 := x.Microsoft()
	line(8, x1, x2, sysOf(num(7)), x, (&x).System())

	arr := [2]deep{d, e}
	for i, v := range arr {
		v.System.N += 100
		arr[i].System.X[1] = v.System.N
	}
	var a any = arr[0]
	line(9, arr[0].System, arr[1].System, a.(deep).System.N, d.System)

	switch v := any(h).(type) {
	case named:
		line(10, "named", v.System())
	}
	ch := make(chan key, 1)
	ch <- key{System: 6}
	got := <-ch
	sl := []deep{d}
	sl = append(sl, e)
	sl[0].System.N = -1
	line(11, got.System, got, len(sl), sl[0].System.N, d.System.N, func() int { System := got.System; return System + 1 }())
}
