package main

import (
	"fmt"
	"strings"
	"unsafe"
)

type withRefs struct {
	name  string
	n     int64
	flag  uint32
	count uint32
	next  *withRefs
	tag   uint8
}

type nums struct {
	a uint8
	c uint32
	d uint64
}

type Hdr struct {
	tag  byte
	pad  [3]byte
	n    int32
	data [64]byte
	tail int64
}

type cell struct {
	id   int32
	vals [3]int16
	end  int16
}

func show(name string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "| PANIC", strings.SplitN(fmt.Sprint(e), "(", 2)[0])
		}
	}()
	fmt.Println(name, "|", f())
}

func main() {
	t := &withRefs{name: "t", n: 0x0102030405060708, flag: 0xAABBCCDD, tag: 9}
	show("field n: first byte", func() string { return fmt.Sprint(*(*byte)(unsafe.Pointer(&t.n))) })
	show("field n: last byte", func() string { return fmt.Sprint(*(*byte)(unsafe.Add(unsafe.Pointer(&t.n), 7))) })
	show("field n: uint16 at 2", func() string { return fmt.Sprint(*(*uint16)(unsafe.Add(unsafe.Pointer(&t.n), 2))) })
	show("field n: uint32 at 4 by arithmetic", func() string {
		return fmt.Sprint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.n)) + 4)))
	})
	show("field flag: as [4]byte, sliced", func() string { return fmt.Sprint((*[4]byte)(unsafe.Pointer(&t.flag))[:]) })
	show("field flag: as [4]byte, indexed", func() string { return fmt.Sprint((*[4]byte)(unsafe.Pointer(&t.flag))[1]) })
	show("field flag: as [4]byte, loaded", func() string { return fmt.Sprint(*(*[4]byte)(unsafe.Pointer(&t.flag))) })
	show("field flag: unsafe.Slice of bytes", func() string { return fmt.Sprint(unsafe.Slice((*byte)(unsafe.Pointer(&t.flag)), 4)) })
	show("field n: as [8]byte, sliced", func() string { return fmt.Sprint((*[8]byte)(unsafe.Pointer(&t.n))[:]) })
	show("field flag: write its top byte", func() string {
		*(*byte)(unsafe.Add(unsafe.Pointer(&t.flag), 3)) = 0x11
		return fmt.Sprint(t.flag == 0x11BBCCDD)
	})
	show("field tag", func() string { return fmt.Sprint(*(*uint8)(unsafe.Pointer(&t.tag)), t.name) })
	show("field n: one past its end, compared", func() string {
		e := unsafe.Add(unsafe.Pointer(&t.n), 8)
		return fmt.Sprint(e != unsafe.Pointer(&t.n), uintptr(e)-uintptr(unsafe.Pointer(&t.n)), *(*byte)(unsafe.Add(e, -1)))
	})

	n := &nums{a: 1, c: 0x04030201, d: 7}
	show("numbers alone: field as [4]byte", func() string {
		v := (*[4]byte)(unsafe.Pointer(&n.c))
		return fmt.Sprint(v[:], v[2], *v)
	})
	var x uint32 = 0x0D0C0B0A
	show("a variable as [4]byte", func() string {
		v := (*[4]byte)(unsafe.Pointer(&x))
		return fmt.Sprint(v[:], v[2], *v)
	})

	g := [3][4]int32{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}}
	show("array of arrays: inside a row", func() string { return fmt.Sprint(*(*int32)(unsafe.Add(unsafe.Pointer(&g[0][0]), 12))) })
	show("array of arrays: into the next row", func() string { return fmt.Sprint(*(*int32)(unsafe.Add(unsafe.Pointer(&g[0][0]), 16))) })
	show("array of arrays: back into the row before", func() string { return fmt.Sprint(*(*int32)(unsafe.Add(unsafe.Pointer(&g[1][0]), -4))) })
	show("array of arrays: unsafe.Slice over all", func() string {
		flat := unsafe.Slice(&g[0][0], 12)
		return fmt.Sprint(flat[3], flat[4], flat[11], len(flat))
	})
	show("array of arrays: from the whole array", func() string { return fmt.Sprint(*(*int32)(unsafe.Add(unsafe.Pointer(&g), 20))) })
	show("array of arrays: a row from the whole", func() string { return fmt.Sprint(*(*[4]int32)(unsafe.Add(unsafe.Pointer(&g), 16))) })
	show("array of arrays: write into the next row", func() string {
		*(*int32)(unsafe.Add(unsafe.Pointer(&g[1][3]), 4)) = 90
		return fmt.Sprint(g[2][0])
	})
	sa := [][4]int32{{1, 2, 3, 4}, {5, 6, 7, 8}}
	show("slice of arrays: into the next element", func() string { return fmt.Sprint(*(*int32)(unsafe.Add(unsafe.Pointer(&sa[0][0]), 16))) })
	show("slice of arrays: from the element", func() string { return fmt.Sprint(*(*int32)(unsafe.Add(unsafe.Pointer(&sa[0]), 20))) })
	cells := []cell{{1, [3]int16{2, 3, 4}, 5}, {6, [3]int16{7, 8, 9}, 10}}
	show("slice of structs with an array: next element", func() string {
		c := (*cell)(unsafe.Add(unsafe.Pointer(&cells[0]), unsafe.Sizeof(cell{})))
		return fmt.Sprint(c.id, c.vals, c.end)
	})
	show("slice of structs with an array: from the array to the field after", func() string {
		return fmt.Sprint(*(*int16)(unsafe.Add(unsafe.Pointer(&cells[0].vals[2]), 2)))
	})
	show("slice of structs with an array: an element's bytes", func() string {
		return fmt.Sprint(unsafe.Slice((*int16)(unsafe.Pointer(&cells[1])), 6))
	})

	hd := &Hdr{tag: 7, n: 9, tail: 11}
	show("struct start from an array field, by rounding", func() string {
		start := (*Hdr)(unsafe.Pointer(uintptr(unsafe.Pointer(&hd.pad[2])) &^ 3))
		return fmt.Sprint(start == hd, start.tag)
	})
	show("inside the array field, rounded", func() string {
		hd.data[16], hd.data[32] = 16, 32
		in := (*byte)(unsafe.Pointer((uintptr(unsafe.Pointer(&hd.data[1])) + 15) &^ 15))
		return fmt.Sprint(*in == 16 || *in == 32 || *in == 0)
	})
	show("the struct is whole", func() string { return fmt.Sprint(hd.tag, hd.n, hd.tail, hd.pad) })

	buf := make([]byte, 256)
	p0 := unsafe.Pointer(&buf[0])
	show("far numbers", func() string {
		low := unsafe.Pointer(uintptr(p0) & 0xfff)
		far := unsafe.Pointer((uintptr(p0) + 1<<30) &^ 0xfffff)
		return fmt.Sprint(uintptr(low) == uintptr(p0)&0xfff, low == p0, uintptr(far) == (uintptr(p0)+1<<30)&^0xfffff, far == p0, len(map[unsafe.Pointer]bool{low: true, far: true, p0: true}))
	})
	show("nil", func() string {
		var np *byte
		return fmt.Sprint(unsafe.Pointer(uintptr(unsafe.Pointer(np))&^63) == nil, uintptr(unsafe.Pointer((uintptr(unsafe.Pointer(np))+100)&^63)))
	})
	show("one past the end of a slice", func() string {
		end := unsafe.Add(p0, 256)
		last := unsafe.Add(end, -1)
		buf[255] = 77
		return fmt.Sprint(end != p0, uintptr(end)-uintptr(p0), *(*byte)(last), last == unsafe.Pointer(&buf[255]))
	})
}
