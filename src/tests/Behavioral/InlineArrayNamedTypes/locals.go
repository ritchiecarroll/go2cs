// Pointer methods of a named array on locals, parameters, package variables and in closures: each variable gets its box.
package main

import (
	"fmt"
	"unsafe"
)

type num [4]byte

func (n *num) Inc()       { n[0]++ }
func (n *num) Add(k byte) { n[1] += k }
func (n num) Get() int    { return int(n[0])*100 + int(n[1]) }
func (n num) Loop(k int) num {
	for range k {
		n.Inc()
	}
	return n
}

type pairOf struct{ A, B num }
type rec struct {
	Id uint32
	V  num
	In pairOf
	Ar [2]pairOf
}

var globalRec rec
var recs = []rec{{Id: 1}, {Id: 2, V: num{5, 5}}}

func local() int {
	var r rec
	r.V.Inc()
	r.In.B.Add(3)
	r.Ar[1].A.Inc()
	return r.V.Get() + r.In.B.Get() + r.Ar[1].A.Get()
}
func param(r rec) rec       { r.V.Inc(); r.In.A.Add(2); return r }
func viaPtr(r *rec)         { r.V.Inc(); r.In.A.Add(2); r.Ar[0].B.Inc() }
func pin(i *pairOf, k byte) { i.A.Inc(); i.B.Add(k) }
func (r rec) byVal() rec    { r.V.Inc(); return r }
func (r *rec) byPtr()       { r.V.Add(9); r.In.B.Inc() }
func named() (r rec) {
	defer r.V.Inc()
	defer func() { r.V.Add(1) }()
	r.V = num{1}
	return r
}
func closure() (out []int) {
	var r rec
	inc := func() { r.V.Inc() }
	inc()
	inc()
	f := r.V.Add
	f(4)
	h := r.V.Get
	r.V.Inc()
	for i := range 3 {
		s := rec{V: num{byte(i)}}
		s.V.Inc()
		out = append(out, s.V.Get())
		defer func() { s.V.Inc(); fmt.Print(s.V.Get(), " ") }()
	}
	return append(out, r.V.Get(), h())
}
func early(b bool) int {
	if b {
		var r rec
		r.V.Inc()
		return r.V.Get()
	} else if r := (rec{V: num{7}}); r.V.Get() > 0 {
		r.V.Inc()
		return r.V.Get()
	}
	switch r := globalRec; {
	case r.Id == 0:
		r.V.Inc()
		return r.V.Get()
	}
	return 0
}

func locals() {
	b := make([]byte, unsafe.Sizeof(rec{}))
	p := (*rec)(unsafe.Pointer(&b[0]))
	fmt.Println(local(), param(*p).V.Get(), p.V.Get(), p.byVal().V.Get(), named().V.Get(), early(true), early(false))
	viaPtr(p)
	p.byPtr()
	pin(&p.In, 6)
	pin(&p.Ar[1], 7)
	fmt.Println(b)
	globalRec.V.Inc()
	globalRec.byPtr()
	viaPtr(&globalRec)
	recs[1].V.Inc()
	viaPtr(&recs[0])
	fmt.Println(globalRec, recs[1].V.Get(), recs[0], recs[1].V.Loop(3), recs[1].V)
	fmt.Println(closure())
	m := map[string]*rec{"a": p}
	m["a"].V.Inc()
	arr := [2]rec{}
	arr[1].V.Inc()
	arr2 := arr
	arr2[1].V.Inc()
	fmt.Println(p.V.Get(), arr[1].V.Get(), arr2[1].V.Get())
	type loc struct {
		rec
		n int
	}
	l := loc{n: 1}
	l.V.Inc()
	l.rec.In.A.Inc()
	l.byPtr()
	fmt.Println(l.V.Get(), l.In.A.Get(), l.In)
}
