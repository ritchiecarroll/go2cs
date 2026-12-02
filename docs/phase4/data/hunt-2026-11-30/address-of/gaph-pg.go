package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Emb struct{ S }
type Inner struct{ in Emb }
type E struct{ e Inner }
type Outer struct{ *E }
type L struct{ f Inner }
type LS []L
type LP struct{ p *LS }

func viaParam(r Outer) {
	f := r.e.in.Inc
	f()
	defer r.e.in.Inc()
	r.e.in.Inc()
}

func main() {
	// method values and deferred calls of a promoted pointer method whose receiver sits behind a hop
	v := Outer{&E{}}
	viaParam(v)
	mo := map[string]*Outer{"a": {&E{}}}
	f1 := mo["a"].e.in.Inc
	f1()
	func() { defer mo["a"].e.in.Inc() }()
	mo["a"].e.in.Inc()
	ls := LS{{}}
	lp := LP{&ls}
	f2 := (*lp.p)[0].f.in.Inc
	f2()
	func() { defer (*lp.p)[0].f.in.Inc() }()
	(*lp.p)[0].f.in.Inc()
	sl := []L{{}}
	f3 := sl[0].f.in.Inc
	f3()
	func() { defer sl[0].f.in.Inc() }()
	sl[0].f.in.Inc()
	done := make(chan bool)
	go func() { sl[0].f.in.Inc(); done <- true }()
	<-done
	fmt.Println(v.e.in.n, mo["a"].e.in.n, ls[0].f.in.n, sl[0].f.in.n)
}
