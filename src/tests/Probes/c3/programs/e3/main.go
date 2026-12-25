package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type S struct {
	a int8
	b int64
	c int16
	d [3]byte
	e string
	f []int
	g any
	h struct{}
}
type Hdr struct {
	n   uint32
	tag [4]uint8
	v   uint64
}
type C struct {
	hits  atomic.Int64
	flag  atomic.Bool
	arr   [3]atomic.Int32
	val   atomic.Value
	ptr   atomic.Pointer[Hdr]
	u     uint64
	plain int32
}
type EmptyTail struct {
	a int32
	z struct{}
}

func main() {
	var s S
	fmt.Println("01", unsafe.Sizeof(s), unsafe.Alignof(s), unsafe.Offsetof(s.b), unsafe.Offsetof(s.c), unsafe.Offsetof(s.d), unsafe.Offsetof(s.e), unsafe.Offsetof(s.f), unsafe.Offsetof(s.g), unsafe.Offsetof(s.h))
	fmt.Println("02", unsafe.Sizeof(EmptyTail{}), unsafe.Sizeof([3]S{}), unsafe.Sizeof(""), unsafe.Sizeof([]int{}), unsafe.Sizeof(any(nil)), unsafe.Sizeof(struct{ a, b bool }{}), unsafe.Sizeof(complex64(0)))
	a := [6]int32{1, 2, 3, 4, 5, 6}
	p := unsafe.Pointer(&a[0])
	p2 := (*int32)(unsafe.Add(p, 8))
	*p2 = 30
	fmt.Println("03", a, *(*int32)(unsafe.Pointer(uintptr(p) + 4)), p2 == &a[2])
	sl := unsafe.Slice(&a[1], 3)
	sl[0] = 20
	fmt.Println("04", a, len(sl), cap(sl), &sl[0] == &a[1])
	sl = append(sl, 99)
	sl[0] = 1000
	fmt.Println("05", a, sl)
	b := []byte("hello world")
	str := unsafe.String(&b[0], 5)
	fmt.Println("06", str, len(str))
	str2 := unsafe.String(unsafe.SliceData(b), len(b))
	b[0] = 'J'
	fmt.Println("07", str, str2)
	bs := unsafe.Slice(unsafe.StringData(str2), len(str2))
	fmt.Println("08", string(bs), &bs[0] == &b[0], unsafe.StringData(str2) == &b[0])
	str3 := *(*string)(unsafe.Pointer(&b))
	b[1] = 'E'
	fmt.Println("09", str3)
	tail := b[6:]
	ts := unsafe.String(unsafe.SliceData(tail), len(tail))
	fmt.Println("10", ts, unsafe.SliceData(tail) == &b[6], *unsafe.SliceData(b[2:]))
	s1 := "substring"
	fmt.Println("11", unsafe.StringData(s1[3:]) == (*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(s1)), 3)), *unsafe.StringData(s1[3:]))
	f := 1.5
	u := *(*uint64)(unsafe.Pointer(&f))
	*(*uint64)(unsafe.Pointer(&f)) = 0x4000000000000000
	fmt.Printf("12 %x %v\n", u, f)
	x := uint32(0x01020304)
	by := (*[4]byte)(unsafe.Pointer(&x))
	by[0] = 0xff
	byc := by[:]
	fmt.Printf("13 %v %x\n", byc, x)
	h := Hdr{n: 1, tag: [4]uint8{1, 2, 3, 4}, v: 0x1122334455667788}
	pn := (*uint32)(unsafe.Pointer(&h))
	*pn = 7
	pt := (*uint8)(unsafe.Pointer(uintptr(unsafe.Pointer(&h)) + unsafe.Offsetof(h.tag) + 2))
	*pt = 33
	pv := (*uint64)(unsafe.Add(unsafe.Pointer(&h), unsafe.Offsetof(h.v)))
	*pv++
	fmt.Println("14", h, *(*uint32)(unsafe.Pointer(&h.tag)))
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&h)), unsafe.Sizeof(h))
	fmt.Println("15", raw[:8])
	hs := []Hdr{{n: 1}, {n: 2}, {n: 3}}
	h1 := (*Hdr)(unsafe.Add(unsafe.Pointer(&hs[0]), unsafe.Sizeof(hs[0])))
	h1.n = 22
	fmt.Println("16", hs, h1 == &hs[1])
	ints := []int32{1, 2, 3, 4}
	u32 := unsafe.Slice((*uint32)(unsafe.Pointer(&ints[0])), len(ints))
	fmt.Println("17", u32)
	bb := []byte{1, 0, 0, 0, 2, 0, 0, 0}
	fmt.Println("18", *(*uint32)(unsafe.Pointer(&bb[4])), *(*uint64)(unsafe.Pointer(&bb[0])), *(*[2]uint32)(unsafe.Pointer(&bb[0])))
	*(*uint16)(unsafe.Pointer(&bb[1])) = 0xabcd
	fmt.Println("19", bb)
	// atomics
	var c C
	c.hits.Add(5)
	c.arr[1].Store(7)
	c.arr[1].Add(1)
	for i := range c.arr {
		c.arr[i].Add(int32(i))
	}
	fmt.Println("20", c.hits.Load(), c.arr[0].Load(), c.arr[1].Load(), c.arr[2].Load())
	atomic.AddUint64(&c.u, ^uint64(0))
	atomic.AddUint64(&c.u, 3)
	atomic.AddInt32(&c.plain, -4)
	fmt.Println("21", c.u, c.plain, atomic.CompareAndSwapInt32(&c.plain, -4, 6), atomic.SwapInt32(&c.plain, 9), c.plain)
	cs := make([]C, 2)
	pc := &cs[1]
	pc.hits.Store(3)
	cs[1].hits.Add(1)
	pc.flag.Store(true)
	fmt.Println("22", cs[1].hits.Load(), cs[0].hits.Load(), cs[1].flag.Load(), pc.flag.CompareAndSwap(true, false), cs[1].flag.Load())
	c.ptr.Store(&h)
	c.ptr.Load().n = 88
	fmt.Println("23", h.n, c.ptr.Load() == &h, c.ptr.CompareAndSwap(&h, nil), c.ptr.Load() == nil)
	c.val.Store([2]int{1, 2})
	vv := c.val.Load().([2]int)
	vv[0] = 9
	fmt.Println("24", c.val.Load(), vv, c.val.CompareAndSwap([2]int{1, 2}, [2]int{3, 4}), c.val.Load())
	ar := [4]uint32{}
	atomic.AddUint32(&ar[2], 5)
	pa := &ar
	atomic.StoreUint32(&pa[3], 6)
	sr := ar[1:]
	atomic.AddUint32(&sr[1], 1)
	fmt.Println("25", ar, atomic.OrUint32(&ar[2], 8), ar[2], atomic.AndUint32(&sr[1], 12), ar)
	mp := map[string]*atomic.Int64{"a": {}}
	mp["a"].Add(4)
	fmt.Println("26", mp["a"].Load())
	var up unsafe.Pointer
	atomic.StorePointer(&up, unsafe.Pointer(&h))
	fmt.Println("27", (*Hdr)(atomic.LoadPointer(&up)).n, atomic.LoadPointer(&up) == unsafe.Pointer(&h))
	uip := uintptr(unsafe.Pointer(&a[3])) - uintptr(unsafe.Pointer(&a[1]))
	fmt.Println("28", uip, uintptr(unsafe.Pointer(&h.v))-uintptr(unsafe.Pointer(&h)))
	var ds [2][3]int16
	ds[1][0] = 5
	fmt.Println("29", *(*int16)(unsafe.Add(unsafe.Pointer(&ds), 6)), unsafe.Sizeof(ds), *(*int16)(unsafe.Add(unsafe.Pointer(&ds[0][0]), 6)))
	flat := (*[6]int16)(unsafe.Pointer(&ds))
	flat[4] = 44
	fmt.Println("30", ds, flat[:])
	type E int
	es := []E{1, 2, 3}
	is := *(*[]int)(unsafe.Pointer(&es))
	is[1] = 22
	fmt.Println("31", es, is, len(is))
	es2 := es[1:]
	is2 := *(*[]int)(unsafe.Pointer(&es2))
	is2[0] = 5
	fmt.Println("32", es, is2, len(is2), cap(is2))
	fmt.Println("33", unsafe.Slice((*int)(nil), 0) == nil, unsafe.String(nil, 0) == "", unsafe.SliceData([]int(nil)) == nil, unsafe.SliceData([]int{}) == nil)
	hp := &h
	ph := *(**uint32)(unsafe.Pointer(&hp))
	fmt.Println("34", *ph)
	cplx := complex(1, 2)
	pr := (*[2]float64)(unsafe.Pointer(&cplx))
	pr[1] = 5
	fmt.Println("35", cplx, pr[:])
	bo := true
	fmt.Println("36", *(*uint8)(unsafe.Pointer(&bo)))
}
