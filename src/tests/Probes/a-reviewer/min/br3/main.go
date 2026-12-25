package main

import (
	"errors"
	"fmt"
)

type S struct {
	a [2]int
	n int
}

type N struct {
	s S
	t [2][2]int
}

var g = [3]int{1, 2, 3}
var gs = S{a: [2]int{1, 2}, n: 3}

func plain() (r [3]int) {
	r[0] = 1
	return
}

func fromGlobal() (r [3]int) {
	r = g
	return
}

func fromGlobalS() (r S) {
	r = gs
	return
}

func captured() (r [3]int, set func(int), get func() [3]int) {
	set = func(v int) { r[0] = v }
	get = func() [3]int { return r }
	r[1] = 7
	return
}

func capturedS() (r S, set func(int), get func() S) {
	set = func(v int) { r.a[0] = v; r.n = v }
	get = func() S { return r }
	r.a[1] = 7
	return
}

func deferred() (r [3]int) {
	defer func() { r[0] += 10 }()
	r[0] = 1
	return
}

func deferredS() (r S) {
	defer func() { r.a[1] += 10; r.n++ }()
	r.a[1] = 1
	return
}

func deferredValue() (r [3]int) {
	defer func() { r[1] = 5 }()
	x := [3]int{1, 2, 3}
	defer func() { x[2] = 99 }()
	return x
}

func recovered(fail bool) (r [3]int, err error) {
	defer func() {
		if e := recover(); e != nil {
			r[2] = -1
			err = fmt.Errorf("recovered: %v", e)
		}
	}()
	r[0] = 4
	if fail {
		panic("boom")
	}
	return
}

func seen() (r [3]int, saw [3]int) {
	defer func() { saw = r; r[2] = 3 }()
	return [3]int{1, 2, 0}, saw
}

func twoDefers() (r [2][2]int) {
	defer func() { r[0][0] *= 2 }()
	defer func() { r[0][0] += 3; r[1][1] = 9 }()
	r[0][0] = 1
	return
}

func deferArg() (r [3]int, logged [][3]int) {
	rec := func(v [3]int) { logged = append(logged, v) }
	defer rec(r)
	r[0] = 5
	defer rec(r)
	r[1] = 6
	return
}

func pair() (a, b [3]int) {
	a[0] = 1
	b = a
	b[1] = 2
	return
}

func addr() (r [3]int, p *[3]int) {
	p = &r
	r[0] = 1
	return
}

func addrS() (r S, p *S) {
	p = &r
	r.a[0] = 1
	return
}

func (s S) with(n int) (r S) {
	r = s
	r.a[0] = n
	return
}

func (s S) self() (r S) {
	r = s
	return
}

func (s S) bump() (r S) {
	s.a[0]++
	r = s
	return
}

func (s S) arr() (r [2]int) {
	r = s.a
	return
}

func (p *S) snap() (r S) {
	r = *p
	return
}

func (p *S) snapArr() (r [2]int, n int) {
	r, n = p.a, p.n
	return
}

func (n N) inner() (r S, t [2][2]int) {
	r, t = n.s, n.t
	return
}

func inner() (r [3]int) {
	r = g
	r[2] = 30
	return
}

func outer() (r [3]int) {
	r = inner()
	return
}

func chain() (r [3]int) { return inner() }

func rec(n int) (r [3]int) {
	if n == 0 {
		return
	}
	r = rec(n - 1)
	r[n%3] += n
	return
}

func points(k int) (r [3]int, err error) {
	for i := range 3 {
		r[i] = i + k
		if i == k {
			return
		}
	}
	switch {
	case k > 5:
		err = errors.New("big")
		return
	}
	if k < 0 {
		r = g
		return
	}
	return
}

func gz[V any](v V) (r V) {
	r = v
	return
}

func gp[V any](v V) (r V, p *V) {
	r = v
	p = &r
	return
}

func gd[V any](v V, mut func(*V)) (r V) {
	defer func() { mut(&r) }()
	r = v
	return
}

type Box[V any] struct{ v V }

func (b Box[V]) get() (r V) {
	r = b.v
	return
}

func (b *Box[V]) take(mut func(*V)) (r V, old V) {
	old = b.v
	mut(&b.v)
	r = b.v
	return
}

func counter() func() (r [3]int) {
	var st [3]int
	return func() (r [3]int) {
		st[0]++
		r = st
		return
	}
}

func static() (r [3]int) {
	r = g
	r[1] += 100
	return
}

func main() {
	{
		a, b := plain(), plain()
		a[1] = 9
		fmt.Println("plain", a, b)
	}
	{
		a := fromGlobal()
		a[0] = 9
		b := fromGlobal()
		s := fromGlobalS()
		s.a[0] = 9
		t := fromGlobalS()
		fmt.Println("fromGlobal", a, b, g, s, t, gs)
	}
	{
		a, set, get := captured()
		set(9)
		b := get()
		a[2] = 5
		b[2] = 6
		fmt.Println("captured", a, b, get())
		s, sset, sget := capturedS()
		sset(9)
		t := sget()
		s.a[1] = 5
		t.n = 6
		fmt.Println("capturedS", s, t, sget())
	}
	{
		a, b := deferred(), deferred()
		a[1] = 2
		s, t := deferredS(), deferredS()
		s.a[0] = 2
		fmt.Println("deferred", a, b, s, t, deferredValue(), twoDefers())
		r1, e1 := recovered(false)
		r2, e2 := recovered(true)
		r1[1] = 8
		fmt.Println("recovered", r1, e1, r2, e2)
		r, saw := seen()
		fmt.Println("seen", r, saw)
		d, logged := deferArg()
		d[2] = 7
		fmt.Println("deferArg", d, logged)
	}
	{
		a, b := pair()
		a[2] = 3
		c, d := pair()
		fmt.Println("pair", a, b, c, d)
		r, p := addr()
		p[1] = 5
		r[2] = 9
		r2, p2 := addr()
		p2[2] = 4
		fmt.Println("addr", r, *p, r2, *p2)
		s, ps := addrS()
		ps.a[1] = 5
		s.n = 9
		fmt.Println("addrS", s, *ps)
	}
	{
		s := S{a: [2]int{1, 2}, n: 3}
		w := s.with(7)
		w.a[1] = 8
		x := s.self()
		x.a[0] = 9
		y, z := s.bump(), s.bump()
		y.a[1] = 0
		ar := s.arr()
		ar[0] = 6
		ps := &s
		sn := ps.snap()
		ps.a[0] = 50
		sa, n := ps.snapArr()
		ps.a[1] = 60
		sa[0] = 70
		fmt.Println("methods", s, w, x, y, z, ar, sn, sa, n)
		nn := N{s: s, t: [2][2]int{{1, 2}, {3, 4}}}
		is, it := nn.inner()
		is.a[0], it[1][0] = 0, 0
		is2, it2 := nn.inner()
		fmt.Println("nested", is, it, is2, it2, nn)
	}
	{
		a, b, c := outer(), chain(), inner()
		a[0], b[0], c[0] = 7, 8, 9
		fmt.Println("chain", a, b, c, outer(), g, rec(5), rec(0))
		for k := -1; k < 8; k += 2 {
			r, err := points(k)
			r[0] += 100
			fmt.Println("points", k, r, err, g)
		}
	}
	{
		a := gz([3]int{1, 2, 3})
		src := [3]int{4, 5, 6}
		b := gz(src)
		b[0] = 9
		c, pc := gp(src)
		pc[1] = 8
		c[2] = 7
		s, sp := gp(gs)
		sp.a[0] = 8
		s.n = 7
		i, ip := gp(5)
		*ip = 6
		d := gd(src, func(p *[3]int) { p[0] += 100 })
		e := gd(gs, func(p *S) { p.a[1] += 100 })
		f := gd("s", func(p *string) { *p += "!" })
		fmt.Println("generic", a, b, src, c, *pc, s, *sp, gs, i, *ip, d, e, f)
		bs := &Box[S]{v: gs}
		rs, olds := bs.take(func(p *S) { p.a[0] = 77 })
		rs.n, olds.n = 0, 0
		bi := Box[int]{v: 4}
		ri, oi := bi.take(func(p *int) { *p = 5 })
		fmt.Println("box", rs, olds, bs.v, bs.get(), ri, oi, bi.get(), src, gs)
	}
	{
		next := counter()
		a, b := next(), next()
		a[1] = 5
		c := next()
		x, y := static(), static()
		x[0] = 0
		fmt.Println("twice", a, b, c, x, y, g)
		lit := func() (r [3]int, s S) {
			defer func() { r[2]++; s.a[1]++ }()
			r[0], s.a[0] = 1, 1
			return
		}
		l1, s1 := lit()
		l1[1] = 4
		l2, s2 := lit()
		fmt.Println("literal", l1, s1, l2, s2)
	}
}
