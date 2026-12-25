package main

import (
	"fmt"
	"hash/crc32"
	"runtime"
	"unsafe"
)

type point struct{ x, y int32 }

type state struct {
	seq   uint32
	items []int
	name  string
	n     int64
	in    point
	f     float64
	flag  bool
	last  uint16
}

type outer struct {
	label string
	st    state
	m     map[string]int
}

type numbers struct {
	a, b uint32
	p    point
}

type wide struct {
	n    int64
	name string
	m    int64
	in   numbers
}

type embedded struct {
	*outer
	state
	k uint32
}

type rec struct {
	name string
	n    uint32
	next *rec
	w    [2]uint64
}

var global = state{seq: 0x0a0b0c0d, items: []int{1}, n: 5}

func bytes4(p *uint32) []byte { return unsafe.Slice((*byte)(unsafe.Pointer(p)), 4) }

func sum(p *int64) uint32 {
	return crc32.ChecksumIEEE(unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p)))
}

// churn moves what nothing holds still.
func churn() {
	var keep [][]byte
	for i := 0; i < 2000; i++ {
		b := make([]byte, 512)
		if i%4 == 0 {
			keep = append(keep, b)
		}
	}
	runtime.GC()
	runtime.KeepAlive(keep)
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	st := &state{seq: 0x01020304, items: []int{7, 8}, name: "st", n: -2, in: point{3, 4}, f: 1.5, flag: true, last: 9}
	try("first field", func() {
		b := unsafe.Slice((*byte)(unsafe.Pointer(&st.seq)), 4)
		fmt.Println("first field", b)
		b[0] = 0xff
		st.seq += 0x100
		churn()
		b[3] = 9
		fmt.Printf("both ways %x %v %v %v\n", st.seq, b, st.items, st.name)
	})
	try("later fields", func() {
		fmt.Println("later fields", unsafe.Slice((*byte)(unsafe.Pointer(&st.n)), 8), unsafe.Slice((*byte)(unsafe.Pointer(&st.last)), 2),
			unsafe.Slice((*byte)(unsafe.Pointer(&st.f)), 8), unsafe.Slice((*byte)(unsafe.Pointer(&st.flag)), 1))
	})
	try("one element", func() {
		s := unsafe.Slice(&st.n, 1)
		s[0] = 42
		churn()
		s[0]++
		fmt.Println("one element", st.n, &s[0] == &st.n, unsafe.SliceData(s) == &st.n)
	})
	try("a struct inside", func() {
		s := unsafe.Slice(&st.in, 1)
		s[0].y = 40
		w := unsafe.Slice((*int32)(unsafe.Pointer(&st.in)), 2)
		w[0] = 30
		b := unsafe.Slice((*byte)(unsafe.Pointer(&st.in)), 8)
		fmt.Println("a struct inside", st.in, w, b, unsafe.Slice((*byte)(unsafe.Pointer(&st.in.y)), 4))
	})
	try("elements", func() {
		recs := []rec{{name: "a", n: 1}, {name: "b", n: 0x01020304}, {name: "c", n: 3}}
		one := unsafe.Slice(&recs[2].n, 1)
		b := unsafe.Slice((*byte)(unsafe.Pointer(&recs[1].n)), 4)
		churn()
		one[0] = 33
		b[0] = 0
		churn()
		fmt.Printf("elements %v %x %v %v\n", recs[2].n, recs[1].n, b, recs[1].name)
		arr := [2]rec{{n: 5}, {n: 6}}
		c := bytes4(&arr[1].n)
		c[1] = 1
		fmt.Println("array element", arr[1].n, c)
	})
	try("nested and embedded", func() {
		o := &outer{label: "o", st: *st, m: map[string]int{"k": 1}}
		b := bytes4(&o.st.seq)
		b[2] = 0
		e := &embedded{outer: o, state: state{seq: 5}, k: 6}
		c, d := bytes4(&e.state.seq), bytes4(&e.k)
		c[0], d[0] = 50, 60
		f := bytes4(&e.outer.st.seq)
		churn()
		fmt.Printf("nested and embedded %x %v %v %v %v\n", o.st.seq, e.state.seq, e.k, f, o.m)
	})
	try("a variable", func() {
		local := state{seq: 1, items: []int{1}}
		b := bytes4(&local.seq)
		b[0] = 2
		global.seq++
		g := bytes4(&global.seq)
		g[3] = 0
		fmt.Printf("a variable %v %x %v\n", local.seq, global.seq, g)
	})
	try("a hash", func() {
		h := sum(&st.n)
		st.n++
		fmt.Println("a hash", h, sum(&st.n))
	})
	try("outlives its pointer", func() {
		b := func() []byte {
			q := &state{seq: 0x11223344, items: []int{1, 2, 3}, name: "gone"}
			return bytes4(&q.seq)
		}()
		churn()
		churn()
		fmt.Println("outlives its pointer", b)
	})
	try("runs inside a plain struct", func() {
		w := &wide{n: 1, name: "w", m: 2, in: numbers{1, 2, point{3, 4}}}
		s := unsafe.Slice(&w.in.a, 2)
		s[1] = 20
		b := unsafe.Slice((*byte)(unsafe.Pointer(&w.in.b)), 12)
		b[4] = 30
		p := unsafe.Slice(&w.in.p.x, 2)
		churn()
		p[1] = 40
		fmt.Println("runs inside a plain struct", *w, s, b, p, &s[0] == &w.in.a, &p[0] == &w.in.p.x)
		ws := []wide{{}, {in: numbers{a: 5, b: 6}}}
		fmt.Println("in an element", unsafe.Slice(&ws[1].in.a, 2), unsafe.Slice((*uint64)(unsafe.Pointer(&ws[1].in)), 2))
	})
	try("a loop over elements", func() {
		rs := make([]rec, 5000)
		for i := range rs {
			rs[i].n = uint32(i)
		}
		var h uint32
		for i := range rs {
			h = h*31 + crc32.ChecksumIEEE(bytes4(&rs[i].n))
		}
		fmt.Println("a loop over elements", h)
	})
	try("many", func() {
		var bs [][]byte
		var all []*state
		for i := 0; i < 300; i++ {
			q := &state{seq: uint32(i), name: fmt.Sprint(i), items: make([]int, i%7)}
			all = append(all, q)
			bs = append(bs, bytes4(&q.seq))
		}
		churn()
		bad := 0
		for i, q := range all {
			bs[i][1] = byte(i)
			if q.seq != uint32(i)&0xff|uint32(i&0xff)<<8|uint32(i)&^0xffff || q.name != fmt.Sprint(i) || len(q.items) != i%7 {
				bad++
			}
		}
		fmt.Println("many", bad)
	})
}
