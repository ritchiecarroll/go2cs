// AddressThroughPointerHop: an address (or a pointer-method call, method value, deferred call or kept
// pointer) whose chain crosses a pointer -- a field promoted through an embedded pointer, a map's pointer
// value, a pointer-returning call, a slice element under a pointer -- and then goes one field deeper.
// The write must land in the storage behind the pointer and be read back through the root.
package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type N int

func (n *N) Inc() { *n += 10 }

type G[T any] struct{ v T }

func (g *G[T]) Set(v T) { g.v = v }

// A field promoted through an embedded pointer: r.e.f is r.(*E).e.f.
type Inner struct {
	f S
	k N
	g G[string]
}
type E struct{ e Inner }
type Outer struct{ *E }

// Two levels of embedding, the pointer one level down.
type Deep struct{ Outer }

func newOuter() Outer { return Outer{&E{e: Inner{f: S{n: 1}, k: 1}}} }

var global = newOuter()

func (r Outer) valueRecv() {
	p := &r.e.f
	p.n += 5
}

func viaParam(r Outer) {
	r.e.f.Inc()
	r.e.k.Inc()
}

func viaResult() (r Outer) {
	r = newOuter()
	p := &r.e.f
	p.n += 100
	return
}

var kept *S

func keep(p *S) { kept = p }

// A map whose values are pointers.
type M2 struct{ f S }
type M1 struct{ f M2 }

// A pointer-returning call.
type Box struct{ m M1 }

var box = &Box{m: M1{f: M2{f: S{n: 1}}}}

func getBox() *Box { return box }

// A slice behind a pointer.
type L2 struct{ f S }
type L1 struct{ f L2 }
type LS []L1
type LP struct{ p *LS }

// A generic owner of the embedded pointer: the embed's view names the instance in C#, GO<T>.
type GV[T any] struct{ v T }
type GE[T any] struct{ e GV[T] }
type GO[T any] struct{ *GE[T] }

func genericOwner[T any](o GO[T], set func(*T)) {
	p := &o.e.v
	set(p)
}

// An array field promoted through the embedded pointer, its element addressed on a value receiver.
type EA struct{ ea [2]Inner }
type OuterA struct{ *EA }

func (r OuterA) elemAddr() {
	p := &r.ea[1].f
	p.Inc()
}

// A deferred promoted method whose receiver is behind the hop.
type Emb struct{ S }
type EI struct{ in Emb }
type OuterI struct{ *EI }

func deferHop(mo map[string]*OuterI) {
	defer mo["a"].in.Inc()
}

// A hop taken inside an index of a promoted method call's receiver.
type MF struct{ f Emb }

func pick(p *S) int {
	p.n++
	return 1
}

func main() {
	// embedded pointer: local, address then write
	r := newOuter()
	p := &r.e.f
	p.n += 5
	fmt.Println("local", r.e.f.n)

	// a pointer method, a method value and a deferred call through it
	r.e.f.Inc()
	inc := r.e.f.Inc
	inc()
	func() {
		defer r.e.f.Inc()
	}()
	fmt.Println("methods", r.e.f.n)

	// named int and generic leaves
	r.e.k.Inc()
	q := &r.e.k
	*q += 1
	g := &r.e.g
	g.Set("set")
	r.e.g.Set(r.e.g.v + "!")
	fmt.Println("leaves", r.e.k, r.e.g.v)

	// a kept pointer, written later
	keep(&r.e.f)
	kept.n = 42
	fmt.Println("kept", r.e.f.n)

	// value receiver, parameter, named result, package variable
	v := newOuter()
	v.valueRecv()
	viaParam(v)
	fmt.Println("recv+param", v.e.f.n, v.e.k)
	fmt.Println("result", viaResult().e.f.n)
	gp := &global.e.f
	gp.n = 7
	fmt.Println("global", global.e.f.n)

	// range and loop variables share the pointer
	all := []Outer{newOuter(), newOuter()}
	for _, o := range all {
		o.e.f.Inc()
	}
	for i := 0; i < 2; i++ {
		o := all[i]
		w := &o.e.f
		w.n += 10
	}
	fmt.Println("range+loop", all[0].e.f.n, all[1].e.f.n)

	// two levels of embedding
	d := Deep{newOuter()}
	t := &d.e.f
	t.n = 9
	fmt.Println("deep", d.e.f.n)

	// a map of pointers
	m := map[string]*M1{"a": {f: M2{f: S{n: 1}}}}
	m["a"].f.f.Inc()
	mp := &m["a"].f.f
	mp.n += 5
	fmt.Println("map", m["a"].f.f.n)

	// a map of pointers whose element embeds a pointer: the map value is the base, never its copy
	mo := map[string]*Outer{"a": {&E{e: Inner{f: S{n: 1}}}}}
	mo["a"].e.f.Inc()
	mop := &mo["a"].e.f
	mop.n += 5
	fmt.Println("map embed", mo["a"].e.f.n)

	// a pointer-returning call
	getBox().m.f.f.Inc()
	cp := &getBox().m.f.f
	cp.n += 5
	fmt.Println("call", box.m.f.f.n)

	// a slice element behind a pointer
	ls := LS{{f: L2{f: S{n: 1}}}, {f: L2{f: S{n: 1}}}}
	lp := LP{p: &ls}
	sp := &(*lp.p)[1].f.f
	sp.n += 5
	(*lp.p)[0].f.f.Inc()
	fmt.Println("slice", ls[0].f.f.n, ls[1].f.f.n)
	gown := GO[int]{&GE[int]{e: GV[int]{v: 1}}}
	genericOwner(gown, func(p *int) { *p += 6 })
	fmt.Println("generic owner", gown.e.v)
	ra := OuterA{&EA{}}
	ra.elemAddr()
	fmt.Println("array elem", ra.ea[1].f.n)
	mi := map[string]*OuterI{"a": {&EI{}}}
	deferHop(mi)
	fmt.Println("defer hop", mi["a"].in.n)
	mf := map[string]*MF{"a": {}}
	var arr [2]Emb
	pa := &arr
	arr[pick(&mf["a"].f.S)].Inc()
	fmt.Println("index hop", mf["a"].f.n, pa[1].n)

	elementChains()
}
