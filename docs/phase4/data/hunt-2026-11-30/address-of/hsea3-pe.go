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

type deep struct{ w wrap }

type emb struct{ wrap }

type viaPtr struct{ p *wrap }

func mkElp() Elp { return Elp{&Ep{e: S{n: 1}}} }

func at[T any](i T) T { return i }

func keys(i int) {
	mss := map[string][]pouter{"a)b": {{}, {}}, "c,d": {{}}, "e]": {{}}}
	pss := [][]pouter{{{}}, {{}, {}}}
	defer func() {
		fmt.Println("keys", mss["a)b"][1].mids[0].n, mss["c,d"][0].mids[1].n, mss["e]"][0].mids[0].n,
			pss[1][0].mids[0].n, pss[1][1].mids[1].n, pss[0][0].mids[0].n)
	}()
	defer mss["a)b"][1].mids[0].inc()
	defer mss["c,d"][0].mids[1].inc()
	defer mss["e]"][0].mids[0].inc()
	defer pss[at[int](i)>>1][0].mids[0].inc()
	defer pss[i&^1>>1][i>>1].mids[1].inc()
	defer pss[len(mss)-3][0].mids[0].inc()
}

func hops() {
	r := [2]deep{{wrap{mkElp()}}, {wrap{mkElp()}}}
	f := r[0].w.in.Bump
	f()
	g := (r[1]).w.in.Bump
	g()
	e := [1]emb{{wrap{mkElp()}}}
	h := e[0].in.Bump
	h()
	v := [1]viaPtr{{&wrap{mkElp()}}}
	k := v[0].p.in.Bump
	k()
	fmt.Println("hops", r[0].w.in.e.n, r[1].w.in.e.n, e[0].in.e.n, v[0].p.in.e.n)
}

func main() {
	keys(2)
	hops()
}
