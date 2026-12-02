package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type Arr [3]C

func (r *Arr) more() {
	s := &(*r)[2]
	s.Inc()
	t := &(*(r))[2]
	t.Inc()
	x := (*(r))
	x[0].n = 99
	y := *(r)
	y[0].n = 98
	(*(r))[1] = C{7}
	(*(r))[1].n++
	(r)[1].n++
	n := 0
	for i := range *(r) {
		n += i
	}
	for _, c := range *(r) {
		n += c.n
	}
	fmt.Println("more", len(*(r)), cap(*(r)), n, x[0].n, y[0].n, r[0].n)
	*(r) = Arr{{1}, {2}, {3}}
}

func (r *Arr) moreBoxed() *Arr {
	s := &(*r)[2]
	s.Inc()
	t := &(*(r))[2]
	t.Inc()
	x := (*(r))
	x[0].n = 99
	(*(r))[1] = C{7}
	(*(r))[1].n++
	(r)[1].n++
	n := 0
	for _, c := range *(r) {
		n += c.n
	}
	fmt.Println("boxed", len(*(r)), n, x[0].n, r[0].n)
	*(r) = Arr{{1}, {2}, {3}}
	return r
}

type St struct {
	a [2]C
	c C
}

func (r *St) st() {
	x := *(r)
	x.c.n = 50
	(*(r)).c.n++
	(*(r)).c.Inc()
	p := &(*(r)).c
	p.Inc()
	q := &(*(r)).a[1]
	q.Inc()
	fmt.Println("st", r.c.n, r.a[1].n, x.c.n)
	*(r) = St{c: C{9}}
}

type Sl []C

func (r *Sl) grow() {
	*(r) = append(*(r), C{4})
	(*(r))[0].n++
	fmt.Println("sl", len(*(r)), (*(r))[0].n)
}

type N int

func (n *N) add() {
	*(n) += 2
	x := *(n)
	*(n) = x * 2
}

type M map[string]*C

func (r *M) put() {
	(*(r))["a"] = &C{1}
	(*(r))["a"].Inc()
	(*r)["a"].Inc()
}

func main() {
	var a Arr
	a.more()
	fmt.Println(a[0].n, a[1].n, a[2].n)
	var b Arr
	pb := b.moreBoxed()
	fmt.Println(pb[0].n, b[1].n, b[2].n)
	var st St
	st.st()
	fmt.Println(st.c.n)
	var sl Sl
	sl.grow()
	var n N
	n.add()
	m := M{}
	m.put()
	fmt.Println(n, m["a"].n)
}
