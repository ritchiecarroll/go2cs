package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type row struct{ cells [3]int }

type mid struct{ counter counter }

type outer struct{ mids [2]mid }

type pmid struct{ counter }

type pouter struct{ mids [2]pmid }

type S struct{ n int }

type Ep struct{ e S }

func (e *Ep) Bump() { e.e.n += 10 }

type Elp struct{ *Ep }
type Ap [2]Elp

type holder struct{ rows []row }

func (h *holder) set(i, j int) {
	p := &h.rows[i].cells[j]
	*p = 8
}

func mk() Ap { return Ap{Elp{&Ep{e: S{n: 1}}}, Elp{&Ep{e: S{n: 1}}}} }

func call(f func()) { f() }

func fill(a *[3]int) { a[1] = 4 }

func deferred() {
	s := []outer{{}, {}}
	ps := []pouter{{}, {}}
	defer func() { fmt.Println("deferred", s[1].mids[1].counter.n, ps[0].mids[1].n) }()
	defer s[1].mids[1].counter.inc()
	defer ps[0].mids[1].inc()
}

func spawned() {
	s := []outer{{}, {}}
	done := make(chan bool)
	go func() { s[1].mids[0].counter.inc(); done <- true }()
	<-done
	call(s[1].mids[0].counter.inc)
	fmt.Println("spawned", s[1].mids[0].counter.n)
}

func pointerToArray() {
	pr := &[2]row{}
	p := &pr[1].cells[2]
	*p = 3
	fmt.Println("pointer to array", pr[1].cells)
}

func promotedValue() {
	r := mk()
	f := r[0].Bump
	f()
	defer func() { fmt.Println("promoted value", r[0].e.n, r[1].e.n) }()
	defer r[1].Bump()
}

func fieldPromoted() {
	var h struct{ a Ap }
	h.a = mk()
	f := h.a[1].Bump
	f()
	fmt.Println("field promoted", h.a[1].e.n)
}

func threeLevels() {
	ss := [][][2]int{{{}, {}}, {{}}}
	p := &ss[0][1][1]
	*p = 5
	fmt.Println("three levels", ss)
}

func passed() {
	s := []row{{}, {}}
	fill(&s[1].cells)
	p, q := &s[0].cells[0], &s[1].cells[2]
	*p, *q = 1, 2
	*p, *q = *q, *p
	*(&s[0].cells[2]) += 7
	fmt.Println("passed", s)
}

func main() {
	deferred()
	spawned()
	pointerToArray()
	promotedValue()
	fieldPromoted()
	threeLevels()
	passed()
	h := &holder{rows: []row{{}, {}}}
	h.set(1, 2)
	fmt.Println("receiver", h.rows)
}
