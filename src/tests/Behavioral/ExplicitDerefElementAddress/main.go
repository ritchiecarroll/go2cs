package main

import (
	"fmt"
	"sync"
)

type row [2]int
type grid [2]row
type cube [2]grid
type inner struct {
	f [2]int
	n int
	g grid
}
type outer struct {
	in inner
	a  [2]inner
	p  *inner
}

var global = &[2][2]int{{1, 2}, {3, 4}}

func param(p *[2][2]int, d *grid, o *outer) {
	*(&(*p)[1][0])++
	r := &(*p)[1][1]
	*r = 50
	q := &(*d)[0][1]
	*q = 60
	w := &(*o).in.f[1]
	*w = 70
	x := &(*o).a[1].f[0]
	*x = 80
	fmt.Println("param", *p, *d, o.in, o.a, r == &p[1][1], q == &d[0][1], w == &o.in.f[1], x == &o.a[1].f[0])
}

func (o *outer) recv() (*int, *int, *row) {
	return &(*o).in.f[0], &(*o).a[0].n, &(*o).in.g[1]
}

func (g *grid) at(i, j int) *int { return &(*g)[i][j] }

type counter struct {
	mu sync.Mutex
	n  int
}

func (c *counter) inc()      { c.n++ }
func (c *counter) next() int { c.n++; return c.n }

func (c *counter) keep() { kept = c }

var kept *counter

type counters *[2]counter

type wrap struct{ counter }
type outerWrap struct {
	id int
	wrap
}

// The same with the method promoted through embeds.
func promoted(p *[2]outerWrap, q *[2][2]outerWrap) {
	(*p)[1].inc()
	(*p)[1].keep()
	kept.n += 10
	fmt.Print(kept == &p[1].counter, " ")
	p[0].keep()
	fmt.Print(kept == &p[0].counter, " ")
	(*q)[1][0].keep()
	kept.n += 20
	fmt.Print(kept == &q[1][0].counter, " ", (*q)[1][0].next(), " ")
	inc := (*q)[1][0].inc
	inc()
	func() { defer (*p)[1].keep() }()
	fmt.Println("promoted", kept == &p[1].counter, p[1].n, q[1][0].n)
}

// An element's pointer method takes the element's address, so its receiver is such an operand too.
func methods(p *[2]counter, d counters, pp **[2][2]counter) {
	(*p)[1].inc()
	fmt.Print((*p)[1].next(), " ")
	inc, next := (*p)[1].inc, (*d)[0].next
	inc()
	fmt.Print(next(), next(), " ")
	func() {
		defer (*p)[1].inc()
		defer fmt.Print((*d)[1].next(), " ")
	}()
	(**pp)[1][0].inc()
	fmt.Print((**pp)[1][0].next(), " ")
	f := (**pp)[1][0].inc
	f()

	(*p)[1].keep()
	kept.n += 10
	fmt.Print(kept == &p[1], " ")
	(**pp)[1][0].keep()
	kept.n += 20
	fmt.Print(kept == &(*pp)[1][0], " ")

	(*p)[0].mu.Lock()
	fmt.Print(p[0].mu.TryLock(), " ")
	(*p)[0].mu.Unlock()
	(**pp)[0][1].mu.Lock()
	fmt.Print((*pp)[0][1].mu.TryLock(), " ")
	(**pp)[0][1].mu.Unlock()
	m := &(*d)[1].mu
	m.Lock()
	fmt.Print(p[1].mu.TryLock(), " ")
	m.Unlock()
	fmt.Println("methods", p[0].n, p[1].n, (*pp)[1][0].n)
}

func core[A ~[2]T, T any](p *A, v T) *T {
	e := &(*p)[1]
	*e = v
	return e
}

func corePointer[P ~*[2][2]T, T any](p P, v T) *T {
	e := &(*p)[1][0]
	*e = v
	row := &(*p)[0]
	row[1] = v
	return e
}

func elem[T any](p *[2][2]T, v T) *T {
	e := &(*p)[0][0]
	*e = v
	return e
}

var calls int

func counted(p *[2][2]int) *[2][2]int { calls++; return p }
func index(i int) int                 { calls = calls*10 + i; return i }

func setSecond(p *row) { *(&(*p)[1]) = 6 }

func get(p *[2][2]int) *[2][2]int { return p }

func main() {
	m := [2][2]int{{1, 2}, {3, 4}}
	p := &m
	r := &(*p)[1][0]
	*r = 30
	r1 := &((*p)[0])[1]
	*r1 = 20
	r2 := &(*p)[1]
	r2[1] = 40
	fmt.Println("local", m, r == &m[1][0], r1 == &p[0][1], r2 == &p[1])
	pa := &p
	r3 := &(*pa)[0][0]
	*r3 = 10
	r4 := &(**pa)[1][1]
	*r4 = 44
	fmt.Println("twice", m, r3 == &m[0][0], r4 == &m[1][1])
	fmt.Println("global", *(&(*global)[1][1]), *(&(*get(global))[0][1]))

	var c3 [2][2][2]int
	q := &c3
	three := &(*q)[1][0][1]
	*three = 7
	two := &(*q)[1][1]
	two[0] = 8
	fmt.Println("three", c3, three == &q[1][0][1])
	c := &cube{}
	n := &(*c)[1][0][1]
	*n = 9
	nr := &(*c)[0][1]
	nr[1] = 5
	fmt.Println("defined", *c, n == &c[1][0][1], *c[1].at(0, 1), c[1].at(0, 1) == n)

	var zero row
	zp := &zero
	z := &(*zp)[0]
	*z = 5
	setSecond(zp)
	zg := new(grid)
	zr := &(*zg)[1]
	zr[0] = 7
	fmt.Println("zero", zero, z == &zero[0], *zg)

	o := &outer{p: &inner{}}
	f := &(*o).in.f[1]
	*f = 1
	fg := &(*o).in.g[1][0]
	*fg = 2
	fa := &(*o).a[1].g[0][1]
	*fa = 3
	fp := &(*(*o).p).f[1]
	*fp = 4
	fp2 := &(*o).p.g[1][1]
	*fp2 = 5
	fmt.Println("field", o.in, o.a, *o.p, f == &o.in.f[1], fg == &o.in.g[1][0], fa == &o.a[1].g[0][1], fp == &o.p.f[1])
	a, b, d := o.recv()
	*a, *b, d[0] = 11, 12, 13
	fmt.Println("recv", o.in, o.a)

	s := &[][2]int{{1, 2}, {3, 4}}
	se := &(*s)[1][0]
	*se = 33
	sa := &[2][]int{{1}, {2}}
	sae := &(*sa)[1][0]
	*sae = 22
	ar := &[2]*[2]int{{1, 2}, {3, 4}}
	are := &(*(*ar)[1])[0]
	*are = 34
	are2 := &(*ar)[1][1]
	*are2 = 35
	st := &[2]inner{}
	ste := &(*st)[1].f[0]
	*ste = 36
	stn := &(*st)[1].n
	*stn = 37
	fmt.Println("mixed", *s, *sa, *ar[1], *st, se == &(*s)[1][0], are == &ar[1][0], ste == &st[1].f[0])
	param(&m, (*grid)(&c[0]), o)
	fmt.Println("sliced", (*p)[1][:1], cap((*p)[1][:1]))
	cs := &[2]counter{}
	cs2 := &[2][2]counter{}
	methods(cs, cs, &cs2)
	promoted(new([2]outerWrap), new([2][2]outerWrap))

	ge, gp, gt := core(&m[1], 91), corePointer(&m, 92), elem(&m, 93)
	fmt.Println("generic", m, ge == &m[1][1], gp == &m[1][0], gt == &m[0][0])

	once := &(*counted(&m))[index(1)][index(0)]
	*once = 94
	fmt.Println("once", calls, m[1][0], once == &m[1][0])

	sl := []int{1, 2, 3, 4}
	ce := &(*(*[4]int)(sl))[2]
	*ce = 95
	ne := &(*new([2][2]int))[1][1]
	*ne = 96
	fmt.Println("converted", sl, *ne, ce == &sl[2])

	lit := func() *int { return &(*p)[0][1] }
	*lit() = 97
	for i := range *p {
		for j := range (*p)[i] {
			v := &(*p)[i][j]
			*v += i*10 + j
		}
	}
	fmt.Println("closure", m)

	func() {
		defer func() { fmt.Println("nil:", recover()) }()
		var np *[2][2]int
		fmt.Println(*(&(*np)[1][0]))
	}()
}
