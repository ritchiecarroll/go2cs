package main

import "fmt"

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type pmid struct{ counter }

type pouter struct{ mids [2]pmid }

type S struct{ n int }

type Ep struct{ e S }

func (e *Ep) Bump() { e.e.n += 10 }

type Elp struct{ *Ep }

type wrap struct{ in Elp }

func shifts(i int) {
	pss := [][]pouter{{{}}, {{}, {}}, {{}}}
	ps := []pouter{{}, {}, {}}
	defer func() {
		fmt.Println("shifts", pss[1][0].mids[1].n, pss[2][0].mids[0].n, ps[1].mids[0].n, pss[0][0].mids[0].n)
	}()
	defer pss[i>>1][0].mids[1].inc()
	defer pss[i<<0][0].mids[0].inc()
	defer ps[i>>1].mids[0].inc()
	f := pss[i-2][0].mids[0].inc
	f()
}

func fieldThenEmbed() {
	r := [2]wrap{{Elp{&Ep{e: S{n: 1}}}}, {Elp{&Ep{e: S{n: 1}}}}}
	f := r[0].in.Bump
	f()
	defer r[1].in.Bump()
	defer func() { fmt.Println("field then embed", r[0].in.e.n, r[1].in.e.n) }()
}

func main() {
	shifts(2)
	fieldThenEmbed()
}
