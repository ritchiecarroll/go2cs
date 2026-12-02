package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

func (c *counter) incDone(done chan bool) { c.n++; done <- true }

type row struct {
	cells [3]int
	c     counter
}

type pmid struct{ counter }

type pouter struct{ mids [2]pmid }

type S struct{ n int }

type Ep struct{ e S }

func (e *Ep) Bump() { e.e.n += 10 }

type Elp struct{ *Ep }

type wrap struct{ in Elp }

type Tp struct{ n int }

func (t *Tp) Bump() { t.n += 10 }

func mkElp() Elp { return Elp{&Ep{e: S{n: 1}}} }

func call(f func()) { f() }

func idx(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nestedShift(i int) {
	pss := [][]pouter{{{}}, {{}, {}}}
	defer func() { fmt.Println("nested shift", pss[1][0].mids[1].n, pss[1][1].mids[0].n) }()
	defer pss[i>>1][0].mids[1].inc()
	defer pss[idx(i > 1)][1].mids[0].inc()
}

func fieldThenEmbed() {
	r := [2]wrap{{mkElp()}, {mkElp()}}
	f := r[0].in.Bump
	f()
	fmt.Println("field then embed", r[0].in.e.n)
}

func mapElement() {
	m := map[string]Elp{"a": mkElp()}
	f := m["a"].Bump
	f()
	fmt.Println("map element", m["a"].e.n)
}

func pointerElements() {
	rp := [2]*Tp{{n: 1}, {n: 2}}
	f := rp[0].Bump
	rp[0] = &Tp{n: 100}
	f()
	fmt.Println("pointer elements", rp[0].n)
}

func nestedArrays() {
	rr := [2][2]Elp{{mkElp(), mkElp()}, {mkElp(), mkElp()}}
	f := rr[0][1].Bump
	old := rr[0][1].Ep
	rr[0][1] = mkElp()
	f()
	fmt.Println("nested arrays", old.e.n, rr[0][1].e.n)
}

func spawned() {
	ps := []pouter{{}, {}}
	done := make(chan bool)
	go ps[0].mids[1].incDone(done)
	<-done
	call(ps[0].mids[1].inc)
	ps[0].mids[1].inc()
	fmt.Println("spawned", ps[0].mids[1].n)
}

type holder struct{ pa *[2]row }

func param(pr *[2]row) {
	p := &pr[1].cells[2]
	*p = 6
	g := pr[0].c.inc
	g()
	defer pr[1].c.inc()
}

func pointerRoots() {
	h := holder{pa: &[2]row{}}
	p := &h.pa[1].cells[2]
	*p = 4
	pp := &h.pa
	q := &(*pp)[0].cells[1]
	*q = 5
	fmt.Println("pointer roots", *h.pa)
	pr := &[2]row{}
	param(pr)
	fmt.Println("param", *pr)
}

func looped() {
	ps := []pouter{{}, {}, {}}
	func() {
		for i := range ps {
			defer ps[i].mids[0].inc()
		}
		ps = append(ps, pouter{})
	}()
	fmt.Println("looped", ps[0].mids[0].n, ps[1].mids[0].n, ps[2].mids[0].n)
}

func valueEmbedArray() {
	var a [2]pmid
	func() {
		defer a[1].inc()
	}()
	g := a[0].inc
	g()
	fmt.Println("value embed array", a[0].n, a[1].n)
}

func main() {
	nestedShift(2)
	fieldThenEmbed()
	mapElement()
	pointerElements()
	nestedArrays()
	spawned()
	pointerRoots()
	looped()
	valueEmbedArray()
}
