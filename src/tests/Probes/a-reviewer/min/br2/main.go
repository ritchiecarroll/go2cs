package main

import (
	"errors"
	"fmt"
)

type S struct {
	a [2]int
	n int
}

func (s *S) inc() { s.a[0]++; s.n++ }

type N struct {
	s S
	t [2][2]int
}

func keptDeferred() (r [3]int, p *[3]int) {
	defer func() { r[0] += 10 }()
	p = &r
	r[0] = 1
	return
}

func keptDeferredS() (r S, get func() S) {
	get = func() S { return r }
	defer func() { r.n += 10; r.a[0] = 5 }()
	r.n = 1
	return
}

func keptRecover(fail bool) (r [3]int, p *[3]int, err error) {
	p = &r
	defer func() {
		if e := recover(); e != nil {
			r[2] = -1
			err = errors.New("rec")
		}
	}()
	r[0] = 4
	if fail {
		panic("x")
	}
	return
}

func keptExplicit() (r [3]int, p *[3]int) {
	p = &r
	defer func() { r[1] = 5 }()
	return [3]int{1, 2, 3}, p
}

func keptExplicitSelf() (r [3]int, p *[3]int) {
	p = &r
	r[0] = 1
	defer func() { r[1] = 5 }()
	return r, p
}

func keptLoop() (r [3]int, ps []*int) {
	for i := range r {
		ps = append(ps, &r[i])
		r[i] = i + 1
	}
	return
}

func keptSlice() (r [3]int, s []int) {
	s = r[:]
	s[0] = 1
	return
}

func keptField() (r S, p *[2]int) {
	p = &r.a
	r.a[0] = 1
	return
}

func keptMethod() (r S, f func()) {
	f = r.inc
	r.n = 1
	return
}

func keptCall() (r S) {
	r.inc()
	r.inc()
	return
}

func (s S) keep() (r S, p *S) {
	r = s
	p = &r
	return
}

func (s S) keepRecv() (r S, p *S) {
	p = &s
	r = s
	return
}

func keptNested() (r N, p *int) {
	p = &r.t[1][0]
	r.t[1][0] = 1
	return
}

func keptInIf(c bool) (r [3]int, p *[3]int) {
	if c {
		p = &r
		r[0] = 1
		return
	}
	r[1] = 2
	return
}

func keptMulti() (a, b [3]int, pa *[3]int) {
	pa = &a
	a[0] = 1
	b = a
	b[1] = 2
	return
}

var sink *[3]int
var sinkS []*S

func keptGlobal() (r [3]int) {
	sink = &r
	r[0] = 1
	return
}

func keptAppend() (r S) {
	sinkS = append(sinkS, &r)
	r.n = len(sinkS)
	return
}

func keptGo() (r [3]int, gate, done chan bool) {
	done = make(chan bool)
	gate = make(chan bool)
	go func() {
		<-gate
		r[2] = 99
		done <- true
	}()
	r[0] = 1
	return
}

func keptStored() (r [3]int, fs []func() int) {
	for i := range r {
		fs = append(fs, func() int { r[i] += 10; return r[i] })
	}
	r[0] = 1
	return
}

func keptPassed() (r [3]int, got int) {
	got = fill(&r)
	return
}

func fill(p *[3]int) int { p[0], p[1], p[2] = 7, 8, 9; return p[1] }

func keptLitResult() (out [3]int, p *[3]int) {
	out, p = func() (r [3]int, q *[3]int) {
		q = &r
		r[0] = 1
		return
	}()
	return
}

func keptRange() (r [3]int, ps []*int) {
	for i := range 2 {
		r[i] = i + 5
	}
	p := &r[2]
	*p = 7
	ps = append(ps, p)
	return
}

func main() {
	{
		r, p := keptDeferred()
		p[1] = 5
		r[2] = 9
		fmt.Println("keptDeferred", r, *p)
		s, get := keptDeferredS()
		s.a[1] = 9
		fmt.Println("keptDeferredS", s, get())
		r1, p1, e1 := keptRecover(false)
		r2, p2, e2 := keptRecover(true)
		p1[1], p2[1] = 6, 6
		fmt.Println("keptRecover", r1, *p1, e1, r2, *p2, e2)
		x, px := keptExplicit()
		px[0] = 0
		y, py := keptExplicitSelf()
		y[2] = 9
		fmt.Println("keptExplicit", x, *px, y, *py)
	}
	{
		r, ps := keptLoop()
		*ps[0], *ps[2] = 50, 70
		r[1] = 60
		q, qs := keptLoop()
		fmt.Println("keptLoop", r, *ps[0], *ps[1], *ps[2], q, *qs[0])
		a, s := keptSlice()
		s[1] = 2
		a[2] = 3
		fmt.Println("keptSlice", a, s)
		f, pf := keptField()
		pf[1] = 2
		f.n = 3
		g, pg := keptField()
		fmt.Println("keptField", f, *pf, g, *pg)
		m, inc := keptMethod()
		inc()
		inc()
		fmt.Println("keptMethod", m, keptCall())
	}
	{
		s := S{a: [2]int{1, 2}, n: 3}
		r, p := s.keep()
		p.a[0] = 9
		r.a[1] = 8
		r2, p2 := s.keepRecv()
		p2.a[1] = 7
		r2.n = 6
		fmt.Println("valueRecv", s, r, *p, r2, *p2)
		n, pn := keptNested()
		*pn = 5
		n.t[0][0] = 4
		fmt.Println("keptNested", n, *pn)
		a, pa := keptInIf(true)
		pa[1] = 5
		b, pb := keptInIf(false)
		fmt.Println("keptInIf", a, *pa, b, pb == nil)
		x, y, px := keptMulti()
		px[2] = 3
		x[1] = 4
		fmt.Println("keptMulti", x, y, *px)
	}
	{
		a := keptGlobal()
		first := sink
		b := keptGlobal()
		sink[1] = 5
		first[2] = 6
		a[0], b[0] = 8, 9
		fmt.Println("keptGlobal", a, b, *first, *sink)
		s1, s2 := keptAppend(), keptAppend()
		sinkS[0].a[0], sinkS[1].a[1] = 7, 8
		s1.n += 10
		fmt.Println("keptAppend", s1, s2, *sinkS[0], *sinkS[1])
		r, gate, done := keptGo()
		close(gate)
		<-done
		fmt.Println("keptGo", r)
		t, fs := keptStored()
		v := fs[0]() + fs[1]() + fs[0]()
		t[2] = 3
		fmt.Println("keptStored", t, v)
		u, got := keptPassed()
		u[0] = 0
		o, po := keptLitResult()
		po[1] = 5
		o[2] = 6
		w, ps := keptRange()
		*ps[0] = 70
		fmt.Println("keptPassed", u, got, o, *po, w, *ps[0])
	}
}
