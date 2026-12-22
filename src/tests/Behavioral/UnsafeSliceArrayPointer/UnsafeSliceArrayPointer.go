// UnsafeSliceArrayPointer: unsafe.Slice over a pointer that names an array, or the bytes of a slice's elements or a variable. Go's slice is
// that storage. The converted one was a copy, so every write through it was lost with no panic. Each line writes
// through the slice and prints the variable.
package main

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"runtime"
	"unsafe"
)

type Words [2]uint32

type mixed struct {
	k   int32
	arr [4]byte
	s   string
}

type flat struct {
	a, b uint32
}

func bytesAt(p unsafe.Pointer, n int) []byte { return unsafe.Slice((*byte)(p), n) }

func arrays() {
	var a [4]byte
	s := unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4)
	s[1] = 9
	a[2] = 8
	fmt.Println("array", a, s, len(s), cap(s), &s[0] == &a[0])
	bytesAt(unsafe.Pointer(&a), 2)[0] = 7
	fmt.Println("part, through a function", a)

	var w Words
	unsafe.Slice((*uint32)(unsafe.Pointer(&w)), 2)[1] = 9
	fmt.Println("defined array", w)

	x := mixed{k: 1, s: "s"}
	unsafe.Slice((*byte)(unsafe.Pointer(&x.arr)), 4)[1] = 9
	fmt.Println("array field", x)

	var g [2][4]byte
	unsafe.Slice((*byte)(unsafe.Pointer(&g[1])), 4)[1] = 9
	fmt.Println("array element", g)

	ss := [2]string{"a", "b"}
	unsafe.Slice((*string)(unsafe.Pointer(&ss)), 2)[1] = "z"
	fmt.Println("strings", ss)
}

type named struct{ S string }

// oneSize: an array read at its own element size is the array's storage, so it converts to an array pointer in turn.
func oneSize() {
	var a [8]byte
	i := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 8)
	p := (*[4]int8)(i)
	p[0], i[7] = -1, -2
	fmt.Println("one size", a, *p)
	ss := [2]string{"a", "b"}
	unsafe.Slice((*named)(unsafe.Pointer(&ss)), 2)[1].S = "z"
	fmt.Println("strings as structs", ss)

	k := uint64(0x4847464544434241)
	b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)
	b[:4:4][0] = 'Q'
	(*[4]byte)(unsafe.Pointer(&b[2]))[:][1] = 'R'
	v := [4]byte(b)
	v[1] = 'x'
	fmt.Println("array of a view", string(b), string(v[:]))
}

func windows() {
	bs := []byte{1, 2, 3, 4}
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs))), 2)[0] = 9
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs[2:]))), 2)[1] = 8
	fmt.Println("windows", bs)
	// past the array, inside the slice it was made from
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs))), 4)[2] = 7
	fmt.Println("past the window", bs)

	t := make([]byte, 10)
	bw := (*[4]byte)(t[4:])
	unsafe.Slice((*uint16)(unsafe.Pointer(bw)), 2)[1] = 0x0403
	unsafe.Slice((*uint16)(unsafe.Pointer(bw)), 3)[2] = 0x0605
	unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(bw), 3)), 3)[2] = 9
	fmt.Println("another type over a window", t)
	ints := []int{1, 2, 3, 4, 5, 6}
	unsafe.Slice((*int)(unsafe.Pointer((*[2]int)(ints[1:]))), 4)[3] = 66
	fmt.Println("one type over a window", ints)
}

func otherElements() {
	pair := [2]uint32{}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&pair)), 8)
	for i := range b {
		b[i] = 1
	}
	pair[1] = 0
	fmt.Println("bytes of words", pair, b[0], b[4])

	var eight [8]byte
	u := unsafe.Slice((*uint32)(unsafe.Pointer(&eight)), 2)
	u[1] = 0x01010101
	fmt.Println("words of bytes", eight)

	keys := [][8]byte{{}, {}}
	unsafe.Slice((*uint64)(unsafe.Pointer(&keys[1])), 1)[0] = 0x0202020202020202
	fmt.Println("a word of an array element", keys)

	x := uint32(0)
	unsafe.Slice((*byte)(unsafe.Pointer(&x)), 4)[3] = 1
	fmt.Println("bytes of a variable", x)

	f := flat{}
	unsafe.Slice((*byte)(unsafe.Pointer(&f)), 8)[4] = 1
	unsafe.Slice(&f.a, 2)[1]++
	fmt.Println("bytes of a struct", f)

	us := []uint32{0, 0}
	unsafe.Slice((*byte)(unsafe.Pointer(&us[0])), 8)[4] = 1
	fmt.Println("bytes of elements", us)

	unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(&eight), 2)), 6)[0] = 3
	fmt.Println("from the middle", eight, len(unsafe.Slice((*byte)(unsafe.Pointer(&eight)), 0)))
}

type Point struct{ X, Y int32 }

func bytesOf[T any](s []T) []byte {
	var z T
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(s))), len(s)*int(unsafe.Sizeof(z)))
}

// elements: a slice of numbers or structs viewed as bytes, which is how Go code fills and serializes buffers.
func elements() {
	pts := []Point{{1, 2}, {3, 4}}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&pts[0])), 16)
	b[0] = 9
	fmt.Println("struct as bytes", pts, b[0])
	unsafe.Slice((*byte)(unsafe.Pointer(&pts[1])), 8)[4] = 7
	unsafe.Slice((*int32)(unsafe.Pointer(&pts[0])), 4)[1] = 8
	fmt.Println("struct as int32", pts)
	unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(pts))), 16)[8] = 6
	fmt.Println("SliceData", pts)
	pts[0].X = 5
	fmt.Println("read back", b[0], len(b), cap(b))

	u16 := []uint16{1, 2, 3}
	unsafe.Slice((*byte)(unsafe.Pointer(&u16[1])), 4)[2] = 9
	f32 := []float32{1, 2}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&f32[0])), 8)[4:], []byte{0, 0, 0x40, 0x40})
	ints := []int{1, 2}
	unsafe.Slice((*byte)(unsafe.Pointer(&ints[0])), 16)[8] = 9
	bools := []bool{false, false}
	unsafe.Slice((*byte)(unsafe.Pointer(&bools[0])), 2)[1] = 1
	c64 := []complex64{1 + 2i, 3 + 4i}
	unsafe.Slice((*float32)(unsafe.Pointer(&c64[0])), 4)[3] = 9
	fmt.Println("others", u16, f32, ints, bools, c64)

	raw := []byte{1, 0, 2, 0, 3, 0, 4, 0}
	unsafe.Slice((*uint16)(unsafe.Pointer(&raw[2])), 3)[0] = 0x0909
	fmt.Println("bytes as uint16", raw)

	g := make([]int32, 3, 8)
	copy(bytesOf(g[1:]), []byte{1, 0, 0, 0, 2})
	fmt.Println("generic", g)
	runtime.GC()
	fmt.Println("after a collection", b[0], b[8], pts)
}

type record struct {
	n    int32
	name [12]byte
	tail int32
}

const text = "a string constant\x00and more\x00"

// strlen is modernc.org/libc's: a view to the end of the page, read up to the NUL.
func strlen(s uintptr) uintptr {
	p := s
	for {
		chunk := 4096 - p%4096
		b := unsafe.Slice((*byte)(unsafe.Pointer(p)), chunk)
		if i := bytes.IndexByte(b, 0); i >= 0 {
			return p + uintptr(i) - s
		}
		p += chunk
	}
}

func goString(s uintptr) string {
	n := strlen(s)
	return string((*[1 << 30]byte)(unsafe.Pointer(s))[:n:n])
}

func goString2(s uintptr) string { return unsafe.String((*byte)(unsafe.Pointer(s)), strlen(s)) }

func attempt(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC")
		}
	}()
	f()
}

// numbers: a pointer made from a number may name a length past its object, as C code does (modernc.org/libc).
func numbers() {
	attempt("constant", func() {
		p := uintptr(unsafe.Pointer(unsafe.StringData(text)))
		fmt.Println("constant", strlen(p), goString(p), goString2(p), strlen(p+2), goString(p+18))
	})
	attempt("bytes", func() {
		b := []byte("hello\x00world\x00")
		p := uintptr(unsafe.Pointer(&b[0]))
		fmt.Println("bytes", strlen(p), goString(p), strlen(p+6), goString2(p+6))
		w := unsafe.Slice((*byte)(unsafe.Pointer(p)), 4096-p%4096)
		w[1] = 'E'
		b[2] = 'L'
		fmt.Println("shared", string(b[:5]), string(w[:5]))
		x := (*int8)(unsafe.Pointer(p))
		y := unsafe.Slice((*byte)(unsafe.Pointer(x)), 4096-p%4096)
		y[0] = 'H'
		fmt.Println("through int8", string(b[:5]))
		runtime.KeepAlive(b)
	})
	attempt("field", func() {
		r := &record{n: 1, tail: 7}
		copy(r.name[:], "field\x00")
		p := uintptr(unsafe.Pointer(&r.name[0]))
		fmt.Println("field", strlen(p), goString(p))
		q := uintptr(unsafe.Pointer(&r.name))
		fmt.Println("field array", strlen(q), goString2(q))
		runtime.KeepAlive(r)
	})
	attempt("words", func() {
		k := uint64(0x0000000044434241)
		p := uintptr(unsafe.Pointer(&k))
		fmt.Println("words", strlen(p), goString(p))
		runtime.KeepAlive(&k)
	})
	attempt("kept array", func() {
		b := []byte("kept\x00")
		p := uintptr(unsafe.Pointer(&b[0]))
		x := (*[1 << 30]byte)(unsafe.Pointer(p))
		fmt.Println("kept array", string(x[:4:4]))
		fmt.Println("kept array", x[1])
		runtime.KeepAlive(b)
	})
	attempt("words over bytes", func() {
		b := make([]byte, 16)
		p := uintptr(unsafe.Pointer(&b[0]))
		u := unsafe.Slice((*uint32)(unsafe.Pointer(p)), 1024)
		u[1] = 0x01020304
		q := (*uint32)(unsafe.Pointer(p))
		z := unsafe.Slice((*uint16)(unsafe.Pointer(q)), 1024)
		fmt.Println("words over bytes", b, z[2])
		runtime.KeepAlive(b)
	})
	attempt("last bytes of a page", func() {
		b := make([]byte, 3*4096)
		p := uintptr(unsafe.Pointer(&b[0]))
		end := (p+4095)&^4095 + 4096
		i := int(end - p)
		copy(b[i-3:], "xyz-over\x00")
		s := uintptr(unsafe.Pointer(&b[i-3]))
		fmt.Println("page", s%4096, strlen(s), goString(s))
		runtime.KeepAlive(b)
	})
}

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

type inside struct {
	a, b uint32
	p    point
}

type wide struct {
	n    int64
	name string
	m    int64
	in   inside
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

// fields: a number field of a struct that holds references, its bytes and its own slice, held still for as long as either lives.
func fields() {
	st := &state{seq: 0x01020304, items: []int{7, 8}, name: "st", n: -2, in: point{3, 4}, f: 1.5, flag: true, last: 9}
	attempt("first field", func() {
		b := unsafe.Slice((*byte)(unsafe.Pointer(&st.seq)), 4)
		fmt.Println("first field", b)
		b[0] = 0xff
		st.seq += 0x100
		churn()
		b[3] = 9
		fmt.Printf("both ways %x %v %v %v\n", st.seq, b, st.items, st.name)
	})
	attempt("later fields", func() {
		fmt.Println("later fields", unsafe.Slice((*byte)(unsafe.Pointer(&st.n)), 8), unsafe.Slice((*byte)(unsafe.Pointer(&st.last)), 2),
			unsafe.Slice((*byte)(unsafe.Pointer(&st.f)), 8), unsafe.Slice((*byte)(unsafe.Pointer(&st.flag)), 1))
	})
	attempt("one element", func() {
		s := unsafe.Slice(&st.n, 1)
		s[0] = 42
		churn()
		s[0]++
		fmt.Println("one element", st.n, &s[0] == &st.n, unsafe.SliceData(s) == &st.n)
	})
	attempt("a struct inside", func() {
		s := unsafe.Slice(&st.in, 1)
		s[0].y = 40
		w := unsafe.Slice((*int32)(unsafe.Pointer(&st.in)), 2)
		w[0] = 30
		b := unsafe.Slice((*byte)(unsafe.Pointer(&st.in)), 8)
		fmt.Println("a struct inside", st.in, w, b, unsafe.Slice((*byte)(unsafe.Pointer(&st.in.y)), 4))
	})
	attempt("elements", func() {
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
	attempt("nested and embedded", func() {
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
	attempt("a variable", func() {
		local := state{seq: 1, items: []int{1}}
		b := bytes4(&local.seq)
		b[0] = 2
		global.seq++
		g := bytes4(&global.seq)
		g[3] = 0
		fmt.Printf("a variable %v %x %v\n", local.seq, global.seq, g)
	})
	attempt("a hash", func() {
		h := sum(&st.n)
		st.n++
		fmt.Println("a hash", h, sum(&st.n))
	})
	attempt("outlives its pointer", func() {
		b := func() []byte {
			q := &state{seq: 0x11223344, items: []int{1, 2, 3}, name: "gone"}
			return bytes4(&q.seq)
		}()
		churn()
		churn()
		fmt.Println("outlives its pointer", b)
	})
	attempt("runs inside a plain struct", func() {
		w := &wide{n: 1, name: "w", m: 2, in: inside{1, 2, point{3, 4}}}
		s := unsafe.Slice(&w.in.a, 2)
		s[1] = 20
		b := unsafe.Slice((*byte)(unsafe.Pointer(&w.in.b)), 12)
		b[4] = 30
		p := unsafe.Slice(&w.in.p.x, 2)
		churn()
		p[1] = 40
		fmt.Println("runs inside a plain struct", *w, s, b, p, &s[0] == &w.in.a, &p[0] == &w.in.p.x)
		ws := []wide{{}, {in: inside{a: 5, b: 6}}}
		fmt.Println("in an element", unsafe.Slice(&ws[1].in.a, 2), unsafe.Slice((*uint64)(unsafe.Pointer(&ws[1].in)), 2))
	})
	attempt("a loop over elements", func() {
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
	attempt("many", func() {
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

func main() {
	elements()
	arrays()
	oneSize()
	windows()
	otherElements()
	numbers()
	fields()
}
