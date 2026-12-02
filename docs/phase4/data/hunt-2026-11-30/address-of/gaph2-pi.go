package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Emb struct{ S }
type EI struct{ in Emb }
type OuterI struct{ *EI }

// The embedded pointer is replaced after the defer statement: Go bound the old pointee.
func deferReplaced(mo map[string]*OuterI) (old *EI) {
	old = mo["a"].EI
	defer mo["a"].in.Inc()
	mo["a"].EI = &EI{}
	return old
}

// The same for a method value.
func valueReplaced(mo map[string]*OuterI) (old *EI) {
	old = mo["a"].EI
	f := mo["a"].in.Inc
	mo["a"].EI = &EI{}
	f()
	return old
}

// The same for a go statement.
func goReplaced(mo map[string]*OuterI) (old *EI) {
	old = mo["a"].EI
	done := make(chan bool)
	go func(inc func()) { inc(); done <- true }(mo["a"].in.Inc)
	mo["a"].EI = &EI{}
	<-done
	return old
}

// An address through the hop, kept across the replacement.
func addrReplaced(o *OuterI) (old *EI) {
	old = o.EI
	p := &o.in.S
	o.EI = &EI{}
	p.Inc()
	return old
}

// A value receiver's array element behind the hop, with the receiver's own pointer replaced after.
type Inner struct{ f S }
type EA struct{ ea [2]Inner }
type OuterA struct{ *EA }

func (r OuterA) elemReplaced() (old *EA) {
	old = r.EA
	p := &r.ea[1].f
	r.EA = &EA{}
	p.Inc()
	return old
}

// A deferred call in a loop: each defer binds its own element.
func deferLoop(xs []*OuterI) {
	for i := range xs {
		defer xs[i].in.Inc()
	}
}

func main() {
	m := map[string]*OuterI{"a": {&EI{}}}
	old := deferReplaced(m)
	fmt.Println("defer", old.in.n, m["a"].in.n)
	old = valueReplaced(m)
	fmt.Println("value", old.in.n, m["a"].in.n)
	old = goReplaced(m)
	fmt.Println("go", old.in.n, m["a"].in.n)
	o := &OuterI{&EI{}}
	old = addrReplaced(o)
	fmt.Println("addr", old.in.n, o.in.n)
	ra := OuterA{&EA{}}
	oa := ra.elemReplaced()
	fmt.Println("elem", oa.ea[1].f.n, ra.ea[1].f.n)
	xs := []*OuterI{{&EI{}}, {&EI{}}}
	deferLoop(xs)
	fmt.Println("loop", xs[0].in.n, xs[1].in.n)
}
