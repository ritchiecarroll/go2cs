package main

import (
	"math"
	"os"
	"sync"
	"time"
	"unsafe"
)

type node struct {
	next, prev *node
	val        int
	in         struct{ a, b int }
}

const N = 1024

var sink int

type kase struct {
	name string
	ops  int
	f    func()
}

func main() {
	nodes := make([]*node, N)
	for i := range nodes {
		nodes[i] = &node{val: i}
	}
	for i := range nodes {
		nodes[i].next = nodes[(i+1)%N]
		nodes[(i+1)%N].prev = nodes[i]
	}
	other := append(append([]*node{}, nodes[1:]...), nodes[0])
	same := append([]*node{}, nodes...)
	ints := make([]int, N)
	elems, elems2, elemsOther := make([]*int, N), make([]*int, N), make([]*int, N)
	fields, fields2, fieldsOther := make([]*int, N), make([]*int, N), make([]*int, N)
	arrs, arrs2 := make([]*[4]int, N), make([]*[4]int, N)
	ifs, ifs2, ifsOther := make([]any, N), make([]any, N), make([]any, N)
	for i := range nodes {
		elems[i], elems2[i], elemsOther[i] = &ints[i], &ints[i], &ints[(i+1)%N]
		fields[i], fields2[i], fieldsOther[i] = &nodes[i].in.b, &nodes[i].in.b, &nodes[i].in.a
		arrs[i] = new([4]int)
		arrs2[i] = arrs[i]
		ifs[i], ifs2[i], ifsOther[i] = nodes[i], nodes[i], nodes[(i+1)%N]
	}
	mn, me, mf, ma, mi := map[*node]int{}, map[*int]int{}, map[*int]int{}, map[*[4]int]int{}, map[any]int{}
	var sm sync.Map
	for i := range nodes {
		mn[nodes[i]], me[elems[i]], mf[fields[i]], ma[arrs[i]], mi[nodes[i]] = i, i, i, i, i
		sm.Store(nodes[i], i)
	}
	eq := func(a, b []*node) func() { return func() { c := 0; for i, p := range a { if p == b[i] { c++ } }; sink += c } }
	eqi := func(a, b []*int) func() { return func() { c := 0; for i, p := range a { if p == b[i] { c++ } }; sink += c } }
	eqa := func(a, b []any) func() { return func() { c := 0; for i, p := range a { if p == b[i] { c++ } }; sink += c } }
	buf := make([]uint64, 512)
	cases := []kase{
		{"struct==equal", N, eq(nodes, same)}, {"struct==unequal", N, eq(nodes, other)},
		{"struct==nil", N, func() { c := 0; for _, p := range nodes { if p == nil { c++ } }; sink += c }},
		{"list-walk", N, func() { c, h := 0, nodes[0]; for p := h.next; p != h; p = p.next { c += p.val }; sink += c }},
		{"map-struct-hit", N, func() { c := 0; for _, p := range nodes { c += mn[p] }; sink += c }},
		{"map-struct-miss", N, func() { c := 0; for _, p := range nodes[:N] { c += mn[p.next.prev] }; sink += c }},
		{"visited-set", N, func() { s := map[*node]bool{}; for _, p := range nodes { s[p] = true }; sink += len(s) }},
		{"elem==equal", N, eqi(elems, elems2)}, {"elem==unequal", N, eqi(elems, elemsOther)},
		{"map-elem-hit", N, func() { c := 0; for _, p := range elems2 { c += me[p] }; sink += c }},
		{"field==equal", N, eqi(fields, fields2)}, {"field==unequal", N, eqi(fields, fieldsOther)},
		{"map-field-hit", N, func() { c := 0; for _, p := range fields2 { c += mf[p] }; sink += c }},
		{"iface==equal", N, eqa(ifs, ifs2)}, {"iface==unequal", N, eqa(ifs, ifsOther)},
		{"map-any-hit", N, func() { c := 0; for _, p := range ifs2 { c += mi[p] }; sink += c }},
		{"syncmap-hit", N, func() { c := 0; for _, p := range nodes { if v, ok := sm.Load(p); ok { c += v.(int) } }; sink += c }},
		{"array==equal", N, func() { c := 0; for i, p := range arrs { if p == arrs2[i] { c++ } }; sink += c }},
		{"array==unequal", N, func() { c := 0; for i, p := range arrs { if p == arrs2[(i+1)%N] { c++ } }; sink += c }},
		{"map-array-hit", N, func() { c := 0; for _, p := range arrs2 { c += ma[p] }; sink += c }},
		{"add-walk-count", 512, func() { p := unsafe.Pointer(&buf[0]); for i := 0; i < 512; i++ { *(*uint64)(p)++; p = unsafe.Add(p, 8) } }},
		{"add-walk-to-end", 512, func() { p, e := unsafe.Pointer(&buf[0]), unsafe.Add(unsafe.Pointer(&buf[0]), 4096); for p != e { *(*uint64)(p)++; p = unsafe.Add(p, 8) } }},
		{"add-walk-to-elem", 511, func() { p, e := unsafe.Pointer(&buf[0]), unsafe.Pointer(&buf[511]); for p != e { *(*uint64)(p)++; p = unsafe.Add(p, 8) } }},
		{"add-typed-to-elem", 511, func() { p, e := &buf[0], &buf[511]; for p != e { *p++; p = (*uint64)(unsafe.Add(unsafe.Pointer(p), 8)) } }},
		{"add-map-keys", 512, func() { s := map[*uint64]bool{}; p := unsafe.Pointer(&buf[0]); for i := 0; i < 512; i++ { s[(*uint64)(p)] = true; p = unsafe.Add(p, 8) }; sink += len(s) }},
	}
	for _, k := range cases {
		if len(os.Args) > 1 && os.Args[1] != k.name {
			continue
		}
		if len(os.Args) < 2 {
			println("NAME", k.name)
			k.f()
			continue
		}
		t := time.Now()
		reps := 0
		for time.Since(t) < 300*time.Millisecond {
			k.f()
			reps++
		}
		reps = reps/12 + 1
		best := math.MaxFloat64
		for r := 0; r < 9; r++ {
			t := time.Now()
			for i := 0; i < reps; i++ {
				k.f()
			}
			if d := float64(time.Since(t).Nanoseconds()) / float64(reps*k.ops); d < best {
				best = d
			}
		}
		println("T", k.name, int(best*1000))
	}
	println("SINK", sink > 0)
}
