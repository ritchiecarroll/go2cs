package main

import "fmt"

type S struct{ n int }

func (s *S) Inc() { s.n++ }

type Emb struct{ S }
type Emb2 struct{ Emb }
type Inner struct {
	in  Emb
	in2 Emb2
}
type E struct{ e Inner }
type Outer struct{ *E }
type M1 struct{ f Emb }

func pick(p *S) int { p.n += 10; return 1 }

func main() {
	// a promoted pointer method whose receiver sits behind the hop
	r := Outer{&E{}}
	r.e.in.Inc()
	r.e.in2.Inc()
	f := r.e.in.Inc
	f()
	func() { defer r.e.in2.Inc() }()
	m := map[string]*M1{"a": {}}
	m["a"].f.Inc()
	g := m["a"].f.Inc
	g()
	sl := []Inner{{}}
	sl[0].in.Inc()
	sl[0].in2.Inc()
	fmt.Println("promoted", r.e.in.n, r.e.in2.n, m["a"].f.n, sl[0].in.n, sl[0].in2.n)

	// a promoted call on a boxed array element whose index takes an address through the hop
	arr := [2]Emb{}
	pa := &arr
	arr[pick(&r.e.in.S)].Inc()
	arr[pick(&m["a"].f.S)].Inc()
	var hold Emb2
	ph := &hold
	hold.Inc()
	fmt.Println("leak", pa[1].n, ph.n, r.e.in.n, m["a"].f.n)
}
