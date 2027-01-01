package main

import (
	"fmt"
	"unsafe"

	"StructFromFieldSlice/nodes"
)

type Row struct {
	rows [3][4]int32
	name string
}

type Ring struct {
	size int
	buf  [8]byte
	tail *Ring
}

type Digest [4]uint32

func (d *Digest) inItsPlace() []uint32 { return d[:] }

type Hash struct {
	d    Digest
	name string
}

func (h *Hash) words() []uint32 { return h.d[:] }

type Pair[T any] struct {
	both [2]T
	note string
}

func pairOf[T any](p *T) *Pair[T] { return (*Pair[T])(unsafe.Pointer(p)) }

type Cell struct {
	a, b int32
}

type Grid struct {
	cells [2]Cell
	label string
}

func (g *Grid) slice(lo, hi, max int) []Cell { return g.cells[lo:hi:max] }

var global Row

func ring(b *byte) *Ring {
	return (*Ring)(unsafe.Add(unsafe.Pointer(b), -int(unsafe.Offsetof(Ring{}.buf))))
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	f()
}

func structs() {
	try("method", func() {
		n := &nodes.Node{Tag: "m"}
		s := n.All()
		fmt.Println("method", nodes.Of(&s[0]) == n, nodes.Of(&s[0]).Tag)
	})
	try("local", func() {
		var n nodes.Node
		n.Tag = "l"
		s := n.Cells[:]
		s[1] = 7
		nodes.Of(&s[0]).Tag += "x"
		fmt.Println("local", n.Tag, n.Cells[1])
	})
	try("value receiver", func() {
		n := nodes.Node{Cells: [4]int32{1, 2, 3, 4}}
		s := n.Tail()
		s[0] = 9
		fmt.Println("value receiver", s, n.Cells)
	})
	try("rows", func() {
		r := &Row{name: "r"}
		s := r.rows[:]
		t := s[0][:]
		u := r.rows[0][:2]
		fmt.Println("rows", (*Row)(unsafe.Pointer(&s[0])) == r, (*Row)(unsafe.Pointer(&t[0])).name, (*Row)(unsafe.Pointer(&u[0])).name)
	})
	try("row up", func() {
		r := &Row{name: "up"}
		u := r.rows[2][1:]
		fmt.Println("row up", (*Row)(unsafe.Add(unsafe.Pointer(&u[0]), -36)).name)
	})
	try("global", func() {
		global.name = "g"
		s := global.rows[:]
		fmt.Println("global", (*Row)(unsafe.Pointer(&s[0])).name)
	})
	try("behind", func() {
		r := &Ring{size: 3}
		s := r.buf[:0]
		s = append(s, 1, 2)
		fmt.Println("behind", ring(&s[0]).size, ring(&s[0]) == r)
	})
	try("defined", func() {
		h := &Hash{name: "h"}
		s := h.words()
		t := h.d[1:3]
		s[1] = 5
		fmt.Println("defined", (*Hash)(unsafe.Pointer(&s[0])).name, t, len(h.d.inItsPlace()), (*Hash)(unsafe.Add(unsafe.Pointer(&t[0]), -4)) == h)
	})
	try("generic", func() {
		p := &Pair[int64]{note: "i"}
		s := p.both[:]
		q := Pair[string]{note: "s"}
		t := q.both[:]
		fmt.Println("generic", pairOf(&s[0]).note, pairOf(&t[0]).note)
	})
	try("max", func() {
		g := &Grid{label: "c"}
		s := g.slice(0, 1, 2)
		s = append(s, Cell{3, 4})
		fmt.Println("max", (*Grid)(unsafe.Pointer(&s[0])).label, g.cells, cap(s), (*Grid)(unsafe.Pointer(&s[0].a)) == g)
	})
	try("nil", func() {
		var g *Grid
		fmt.Println(len(g.cells[:]))
	})
	try("bounds", func() {
		g := &Grid{}
		n := 3
		fmt.Println(len(g.cells[n:]))
	})
	try("copy", func() {
		g := Grid{label: "one"}
		s := g.cells[:]
		h := g
		h.label = "two"
		u := h.cells[:]
		fmt.Println("copy", (*Grid)(unsafe.Pointer(&s[0])).label, (*Grid)(unsafe.Pointer(&u[0])).label)
	})
	try("range and copy", func() {
		g := &Grid{label: "rc"}
		copy(g.cells[:], []Cell{{1, 2}, {3, 4}})
		for i, c := range g.cells[:] {
			fmt.Print(i, c, " ")
		}
		fmt.Println(len(g.cells[1:]), cap(g.cells[:1]))
	})
	try("map and field slice", func() {
		m := map[string]*Grid{"a": {label: "ma"}}
		s := m["a"].cells[:]
		fmt.Println("map", (*Grid)(unsafe.Pointer(&s[0])).label)
	})
}
