package main

import (
	"fmt"
	"iter"
	"sync"
)

type A = [2]int
type Rec struct {
	a [2]int
	s string
}
type Box[T any] struct{ v T }

func (b Box[T]) Get() T              { return b.v }
func (b *Box[T]) Set(v T)            { b.v = v }
func (b *Box[T]) Ptr() *T            { return &b.v }
func (b Box[T]) With(v T) Box[T]     { b.v = v; return b }
func (b *Box[T]) Swap(v T) T { old := b.v; b.v = v; return old }
func (b *Box[T]) Update(f func(T) T) { b.v = f(b.v) }

var shared = [2]int{1, 2}
var sharedRec = Rec{a: [2]int{1, 2}}

func bump()                             { shared[0]++; sharedRec.a[0]++ }
func readAfter(a [2]int, f func()) int  { f(); return a[0] }
func readRec(r Rec, f func()) int       { f(); return r.a[0] }
func gReadAfter[T any](a T, f func()) T { f(); return a }
func gRead2[T ~[2]int](a T, f func()) int {
	x := a[0]
	f()
	return x*100 + a[0]
}
func (r Rec) Later() func() int     { return func() int { return r.a[0] } }
func later(a [2]int) func() int     { return func() int { return a[0] } }
func gLater[T any](v T) func() T    { return func() T { return v } }
func gDefer[T any](v T, p *[]any)   { defer func() { *p = append(*p, v) }(); bump() }
func gDeferArg[T any](v T, p *[]any) {
	defer func(x T) { *p = append(*p, x) }(v)
	bump()
}
func gPair[T any](a, b T) [2]T      { return [2]T{a, b} }
func gSlice[T any](v ...T) []T      { return append([]T{}, v...) }
func gSlice2[T any](v T, n int) []T {
	var r []T
	for range n {
		r = append(r, v)
	}
	return r
}
func gFill[T any](s []T, v T) {
	for i := range s {
		s[i] = v
	}
}
func gMap[K comparable, V any](k K, v V) map[K]V { m := map[K]V{}; m[k] = v; return m }
func gGet[K comparable, V any](m map[K]V, k K) (V, bool) { v, ok := m[k]; return v, ok }
func gFilter[T any](s []T, f func(T) bool) (r []T) {
	for _, v := range s {
		if f(v) {
			r = append(r, v)
		}
	}
	return
}
func gReduce[T, U any](s []T, u U, f func(U, T) U) U {
	for _, v := range s {
		u = f(u, v)
	}
	return u
}
func gFirst[T any](s []T) T { return s[0] }
func gLast[T any](s []T) (v T) {
	for _, v = range s {
	}
	return
}
func gChan[T any](v T) chan T { c := make(chan T, 2); c <- v; c <- v; return c }
func gAny[T any](v any) T     { return v.(T) }
func gSwitch[T any](v any) T {
	switch x := v.(type) {
	case T:
		return x
	}
	var z T
	return z
}
func gRot[T any](a, b, c *T) { *a, *b, *c = *b, *c, *a }
func gSet[T any](p *T, v T)  { *p = v }
func gExch[T any](p *T, v T) T { o := *p; *p = v; return o }
func gRev[T any](s []T) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
func seq(n int) iter.Seq[[2]int] {
	return func(yield func([2]int) bool) {
		var a [2]int
		for i := range n {
			a[0] = i
			if !yield(a) {
				return
			}
		}
	}
}
func gCollect[T any](s iter.Seq[T]) (r []T) {
	for v := range s {
		r = append(r, v)
	}
	return
}
func namedRes() (a [2]int) {
	defer func() { a[1] = 50 }()
	a = shared
	a[0] = 40
	return a
}
func namedRes2() (a [2]int, p *[2]int) { p = &a; a[0] = 1; return a, p }

type Ring struct {
	q    [3]Rec
	h, n int
}

func (r *Ring) Push(x Rec) { r.q[(r.h+r.n)%3] = x; r.n++ }
func (r *Ring) Pop() Rec   { x := r.q[r.h]; r.h = (r.h + 1) % 3; r.n--; return x }
func (r *Ring) Peek() *Rec { return &r.q[r.h] }

func main() {
	reset := func() { shared = [2]int{1, 2}; sharedRec = Rec{a: [2]int{1, 2}} }
	fmt.Println("01", readAfter(shared, bump), readRec(sharedRec, bump), gReadAfter(shared, bump), gReadAfter(sharedRec, bump), gRead2(shared, bump))
	reset()
	l1, l2, l3, l4 := later(shared), sharedRec.Later(), gLater(shared), gLater(sharedRec)
	bump()
	fmt.Println("02", l1(), l2(), l3(), l4())
	var out []any
	gDefer(shared, &out)
	gDeferArg(shared, &out)
	gDefer(sharedRec, &out)
	fmt.Println("03", out)
	reset()
	pr := gPair(shared, shared)
	pr[0][0] = 9
	gs := gSlice(shared, shared)
	gs[0][0] = 10
	g2 := gSlice2(shared, 2)
	g2[0][0] = 11
	fmt.Println("04", pr, gs, g2, shared)
	fl := make([][2]int, 3)
	gFill(fl, shared)
	fl[0][0] = 12
	fr := make([]Rec, 2)
	gFill(fr, sharedRec)
	fr[0].a[0] = 13
	fmt.Println("05", fl, fr, shared, sharedRec)
	m := gMap("k", shared)
	v, ok := gGet(m, "k")
	v[0] = 14
	m2 := gMap(shared, sharedRec)
	bump()
	v2, ok2 := gGet(m2, [2]int{1, 2})
	fmt.Println("06", m, v, ok, m2, v2, ok2)
	reset()
	ft := gFilter(fl, func(a [2]int) bool { a[1]++; return a[0] != 12 })
	ft[0][1] = 77
	fmt.Println("07", ft, fl)
	rd := gReduce(fl, [2]int{}, func(u, a [2]int) [2]int { u[0] += a[0]; u[1] += a[1]; return u })
	f1 := gFirst(fl)
	f1[0] = 0
	la := gLast(fl)
	la[0] = 0
	fmt.Println("08", rd, f1, la, fl)
	c := gChan(shared)
	r1, r2 := <-c, <-c
	r1[0] = 15
	fmt.Println("09", r1, r2, shared)
	var i any = shared
	a1 := gAny[[2]int](i)
	a1[0] = 16
	a2 := gSwitch[[2]int](i)
	a2[1] = 17
	a3 := i.([2]int)
	a3[0] = 18
	a4, _ := i.([2]int)
	a4[0] = 19
	fmt.Println("10", i, a1, a2, a3, a4)
	// box
	b := Box[[2]int]{shared}
	b2 := b
	bp := b.Ptr()
	b.v[0] = 20
	g := b.Get()
	g[1] = 21
	w := b.With([2]int{5, 5})
	w.v[0] = 6
	fmt.Println("11", b, b2, g, w, *bp, shared)
	sl := b.v[:]
	b.Set([2]int{22, 23})
	fmt.Println("12", sl, *bp, b)
	old := b.Swap([2]int{24, 25})
	fmt.Println("13", sl, *bp, b, old)
	b.Update(func(a [2]int) [2]int { a[0] *= 2; return a })
	fmt.Println("14", sl, *bp, b)
	br := Box[Rec]{sharedRec}
	bs := br.v.a[:]
	br.Set(Rec{a: [2]int{30, 31}})
	fmt.Println("15", bs, br)
	// generic pointer ops with outstanding slices
	x, y, z := [2]int{1, 1}, [2]int{2, 2}, [2]int{3, 3}
	sx := x[:]
	gRot(&x, &y, &z)
	sx[1] = 100
	fmt.Println("16", x, y, z, sx)
	gSet(&x, [2]int{7, 7})
	fmt.Println("17", x, sx)
	ox := gExch(&x, y)
	ox[0] = 9
	fmt.Println("18", x, y, sx, ox)
	rs := [][2]int{{1, 1}, {2, 2}, {3, 3}}
	r0 := rs[0][:]
	p0 := &rs[0][1]
	gRev(rs)
	r0[0] = 50
	*p0 = 51
	fmt.Println("19", rs, r0)
	gFill(rs, [2]int{8, 8})
	fmt.Println("20", rs, r0, *p0)
	// iterators
	fmt.Println("21", gCollect(seq(3)))
	var col [][2]int
	for v := range seq(3) {
		v[1]++
		col = append(col, v)
	}
	fmt.Println("22", col)
	fmt.Println("23", namedRes(), shared)
	n1, np := namedRes2()
	np[0] = 60
	fmt.Println("24", n1, *np)
	// concrete locals
	o1 := shared
	bump()
	o2 := sharedRec
	bump()
	pp := &shared
	o3 := *pp
	pp[0] = 70
	fmt.Println("25", o1, o2, o3, shared, sharedRec)
	hist := map[int][2]int{}
	for i := 0; i < 3; i++ {
		prev := shared
		shared[1] += i
		hist[i] = prev
	}
	fmt.Println("26", hist)
	var rg Ring
	q := Rec{s: "q"}
	for i := range 5 {
		q.a[0] = i
		if rg.n == 3 {
			d := rg.Pop()
			d.a[1] = 99
			rg.Peek().a[1]++
		}
		rg.Push(q)
	}
	fmt.Println("27", rg)
	cur := rg.Pop()
	rg.Push(Rec{a: [2]int{-1, -1}})
	fmt.Println("28", cur)
	var wg sync.WaitGroup
	res := make([][2]int, 3)
	arg := [2]int{}
	for i := range 3 {
		arg[0] = i
		wg.Add(1)
		go func(a [2]int) { defer wg.Done(); res[a[0]] = a }(arg)
	}
	wg.Wait()
	fmt.Println("29", res)
	tmp := [3][2]int{{1, 2}, {3, 4}, {5, 6}}
	first := tmp[0]
	for i := 0; i < 2; i++ {
		tmp[i] = tmp[i+1]
	}
	tmp[2] = first
	fmt.Println("30", tmp, first)
	st := []Rec{{a: [2]int{1, 2}}, {a: [2]int{3, 4}}}
	key := st[1]
	st[1] = st[0]
	st[0] = key
	key.a[0] = 1000
	fmt.Println("31", st)
	var once [2]int
	fn := func() [2]int { return once }
	h1 := fn()
	once[0] = 1
	h2 := fn()
	h2[1] = 2
	fmt.Println("32", h1, h2, once)
	cond := shared
	if len(hist) > 100 {
		cond = tmp[0]
	}
	cond[0] = -1
	mn := min(3, 4)
	fmt.Println("33", cond, shared, mn)
	sf := struct {
		Rec
		b Box[[2]int]
	}{sharedRec, b}
	sf2 := sf
	sf2.a[0] = -3
	sf2.b.v[0] = -4
	sf2.Rec.s = "zz"
	fmt.Println("34", sf, sf2)
}
