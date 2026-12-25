package main

// Followups3: a swap of generic structs that hold a type parameter's array, and the address of an element of such an
// array reached from a method's receiver.

import "fmt"

type row3 [3]int

type box[B ~[3]int] struct {
	n   int
	row B
}

type pair[B ~[3]int] struct{ x, y box[B] }

type outer[B ~[3]int] struct{ in box[B] }

type plain struct {
	n   int
	row [3]int
}

type cell struct{ v int }

func (c *cell) set(v int) { c.v = v }

func (c cell) get() int { return c.v }

type owner[A ~[2]cell] struct {
	arr A
	n   int
}

func (o *owner[A]) addr(i int) *int { return &o.arr[i].v }

func (o *owner[A]) elem(i int) *cell { return &o.arr[i] }

func (o *owner[A]) setVia(i, v int) { o.arr[i].set(v) }

func (o *owner[A]) star(i int) *int { return &(*o).arr[i].v }

func (o *owner[A]) later(i int) func(int) { return func(v int) { p := &o.arr[i].v; *p = v } }

func (o *owner[A]) counted(i int) (*int, int) {
	o.n++
	return &o.arr[i].v, o.n
}

func (o *owner[A]) read(i int) int { return o.arr[i].get() + o.arr[i].v }

func (o owner[A]) copyAddr(i, v int) int {
	p := &o.arr[i].v
	*p = v
	return o.arr[i].v
}

type nested[A ~[2]cell] struct{ in owner[A] }

func (n *nested[A]) addr(i int) *int { return &n.in.arr[i].v }

type through[A ~[2]cell] struct{ p *owner[A] }

func (w *through[A]) addr(i int) *int { return &w.p.arr[i].v }

type table[A ~[2]R, R ~[2]cell] struct{ rows A }

func (t *table[A, R]) addr(i, j int) *int { return &t.rows[i][j].v }

type concrete struct{ arr [2]cell }

func (o *concrete) addr(i int) *int { return &o.arr[i].v }

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name+":", f())
}

func mk[B ~[3]int](n int) box[B] {
	var z B
	z[0] = n
	return box[B]{n, z}
}

func swapLocals[B ~[3]int](v int) string {
	a, b := mk[B](1), mk[B](2)
	sa, sb := a.row[:], b.row[:]
	a, b = b, a
	sa[2], sb[2] = v, v+1
	return fmt.Sprint(a, b)
}

func rotate[B ~[3]int](v int) string {
	a, b, c := mk[B](1), mk[B](2), mk[B](3)
	sa, sb, sc := a.row[:], b.row[:], c.row[:]
	a, b, c = b, c, a
	sa[2], sb[2], sc[2] = v, v+1, v+2
	return fmt.Sprint(a, b, c)
}

func swapElems[B ~[3]int](v int) string {
	s := []box[B]{mk[B](1), mk[B](2)}
	s0, s1 := s[0].row[:], s[1].row[:]
	s[0], s[1] = s[1], s[0]
	s0[2], s1[2] = v, v+1
	return fmt.Sprint(s)
}

func swapFields[B ~[3]int](v int) string {
	h := pair[B]{mk[B](1), mk[B](2)}
	sx, sy := h.x.row[:], h.y.row[:]
	h.x, h.y = h.y, h.x
	sx[2], sy[2] = v, v+1
	return fmt.Sprint(h)
}

func swapPointers[B ~[3]int](v int) string {
	a, b := mk[B](1), mk[B](2)
	p, q := &a, &b
	sa, sb := a.row[:], b.row[:]
	*p, *q = *q, *p
	sa[2], sb[2] = v, v+1
	return fmt.Sprint(a, b)
}

func swapOuter[B ~[3]int](v int) string {
	a, b := outer[B]{mk[B](1)}, outer[B]{mk[B](2)}
	sa, sb := a.in.row[:], b.in.row[:]
	a, b = b, a
	sa[2], sb[2] = v, v+1
	return fmt.Sprint(a, b)
}

func swapInner[B ~[3]int](v int) string {
	a, b := mk[B](1), mk[B](2)
	sa, sb := a.row[:], b.row[:]
	a.row, b.row = b.row, a.row
	sa[2], sb[2] = v, v+1
	return fmt.Sprint(a, b)
}

func swapArrayElems[B ~[3]int](v int) string {
	arr := [2]box[B]{mk[B](1), mk[B](2)}
	s0, s1 := arr[0].row[:], arr[1].row[:]
	arr[0], arr[1] = arr[1], arr[0]
	s0[2], s1[2] = v, v+1
	return fmt.Sprint(arr)
}

func notASwap[B ~[3]int](v int) string {
	a, b := mk[B](1), mk[B](2)
	sa := a.row[:]
	n := 0
	a, n = b, 5
	sa[2] = v
	b.row[1] = 9
	return fmt.Sprint(a, b, n)
}

func swapPlain(v int) string {
	a, b := plain{1, [3]int{1}}, plain{2, [3]int{2}}
	sa, sb := a.row[:], b.row[:]
	a, b = b, a
	sa[2], sb[2] = v, v+1
	return fmt.Sprint(a, b)
}

func main() {
	try("swap locals", func() string { return swapLocals[[3]int](4) + " " + swapLocals[row3](41) })
	try("rotate three", func() string { return rotate[[3]int](5) + " " + rotate[row3](51) })
	try("swap slice elements", func() string { return swapElems[[3]int](6) + " " + swapElems[row3](61) })
	try("swap fields", func() string { return swapFields[[3]int](7) + " " + swapFields[row3](71) })
	try("swap through pointers", func() string { return swapPointers[[3]int](8) + " " + swapPointers[row3](81) })
	try("swap outer structs", func() string { return swapOuter[[3]int](9) + " " + swapOuter[row3](91) })
	try("swap the inner arrays", func() string { return swapInner[[3]int](10) + " " + swapInner[row3](101) })
	try("swap array elements", func() string { return swapArrayElems[[3]int](11) + " " + swapArrayElems[row3](111) })
	try("not a swap", func() string { return notASwap[[3]int](12) })
	try("swap plain", func() string { return swapPlain(13) })

	try("receiver element field", func() string {
		o := &owner[[2]cell]{arr: [2]cell{}}
		*o.addr(1) = 3
		return fmt.Sprint(*o)
	})
	try("receiver element", func() string {
		o := &owner[[2]cell]{arr: [2]cell{}}
		o.elem(0).v = 4
		o.elem(1).set(5)
		return fmt.Sprint(*o)
	})
	try("receiver element method", func() string {
		o := owner[[2]cell]{arr: [2]cell{}}
		o.setVia(1, 6)
		return fmt.Sprint(o, o.read(1))
	})
	try("receiver starred", func() string {
		o := &owner[[2]cell]{arr: [2]cell{}}
		*o.star(0) = 7
		return fmt.Sprint(*o)
	})
	try("receiver in a closure", func() string {
		o := &owner[[2]cell]{arr: [2]cell{}}
		set := o.later(1)
		set(8)
		return fmt.Sprint(*o)
	})
	try("receiver with another write", func() string {
		o := &owner[[2]cell]{arr: [2]cell{}}
		p, n := o.counted(0)
		*p = 9
		return fmt.Sprint(*o, n)
	})
	try("value receiver", func() string {
		o := owner[[2]cell]{arr: [2]cell{}}
		got := o.copyAddr(1, 10)
		return fmt.Sprint(o, got)
	})
	try("receiver in a slice", func() string {
		os := []owner[[2]cell]{{arr: [2]cell{}}, {arr: [2]cell{}}}
		*os[1].addr(0) = 11
		return fmt.Sprint(os)
	})
	try("receiver as a field", func() string {
		n := nested[[2]cell]{in: owner[[2]cell]{arr: [2]cell{}}}
		*n.addr(1) = 12
		*n.in.addr(0) = 13
		return fmt.Sprint(n)
	})
	try("through a pointer field", func() string {
		w := through[[2]cell]{&owner[[2]cell]{arr: [2]cell{}}}
		*w.addr(1) = 14
		return fmt.Sprint(*w.p)
	})
	try("two levels", func() string {
		t := table[[2][2]cell, [2]cell]{rows: [2][2]cell{}}
		*t.addr(1, 0) = 15
		return fmt.Sprint(t)
	})
	try("method value", func() string {
		o := &owner[[2]cell]{arr: [2]cell{}}
		f := o.addr
		*f(1) = 16
		return fmt.Sprint(*o)
	})
	try("concrete receiver", func() string {
		var o concrete
		*o.addr(1) = 17
		return fmt.Sprint(o)
	})
}
