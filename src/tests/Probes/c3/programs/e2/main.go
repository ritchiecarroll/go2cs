package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync/atomic"
	"unsafe"
)

type Header struct {
	Magic uint32
	Ver   uint16
	Flags uint16
	Size  uint64
	Name  [8]byte
}
type Point struct{ X, Y, Z float32 }
type Color uint32
type RGBA struct{ R, G, B, A uint8 }
type Cnt struct {
	_ [4]byte
	n atomic.Uint64
	m [2]struct{ v atomic.Int32; pad int32 }
}
type nodeT struct {
	v    int
	next atomic.Pointer[nodeT]
}
type LF struct{ head atomic.Pointer[nodeT] }

func (l *LF) Push(v int) {
	n := &nodeT{v: v}
	for {
		h := l.head.Load()
		n.next.Store(h)
		if l.head.CompareAndSwap(h, n) {
			return
		}
	}
}
func (l *LF) Pop() (int, bool) {
	for {
		h := l.head.Load()
		if h == nil {
			return 0, false
		}
		if l.head.CompareAndSwap(h, h.next.Load()) {
			return h.v, true
		}
	}
}
func b2s(b []byte) string { return unsafe.String(unsafe.SliceData(b), len(b)) }
func s2b(s string) []byte { return unsafe.Slice(unsafe.StringData(s), len(s)) }
func bytesOf[T any](p *T) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p))
}
func cast[T, U any](s []T) []U {
	if len(s) == 0 {
		return nil
	}
	var t T
	var u U
	return unsafe.Slice((*U)(unsafe.Pointer(&s[0])), len(s)*int(unsafe.Sizeof(t))/int(unsafe.Sizeof(u)))
}

func main() {
	buf := make([]byte, 32)
	binary.LittleEndian.PutUint32(buf, 0xCAFEBABE)
	binary.LittleEndian.PutUint16(buf[4:], 7)
	binary.LittleEndian.PutUint64(buf[8:], 1<<40)
	copy(buf[16:], "abcdefgh")
	h := (*Header)(unsafe.Pointer(&buf[0]))
	fmt.Printf("01 %x %d %d %s\n", h.Magic, h.Ver, h.Size, h.Name[:3])
	h.Flags = 0x0102
	h.Size++
	fmt.Println("02", buf[6:9])
	h.Name[1] = 'Z'
	fmt.Println("03", string(buf[16:24]))
	hc := *h
	hc.Ver = 9
	hc.Name[0] = '!'
	fmt.Println("04", h.Ver, hc.Ver, string(buf[16:18]), string(hc.Name[:]))
	pts := []Point{{1, 2, 3}, {4, 5, 6}}
	fl := cast[Point, float32](pts)
	fl[4] = 50
	fmt.Println("05", pts, fl, len(fl))
	fb := unsafe.Slice((*byte)(unsafe.Pointer(&pts[1])), 12)
	fmt.Println("06", fb[:4])
	fb[3] = 0x41
	fmt.Println("07", pts[1].X)
	cols := []Color{0x01020304, 0xAABBCCDD}
	rg := cast[Color, RGBA](cols)
	rg[1].A = 0
	fmt.Printf("08 %v %x\n", rg, cols)
	u64 := []uint64{1, 2}
	u8 := cast[uint64, byte](u64)
	u8[8] = 9
	fmt.Println("09", u64, len(u8), cast[byte, uint64](u8))
	v := uint64(0x0102030405060708)
	bv := bytesOf(&v)
	bv[0] = 0xff
	fmt.Printf("10 %x %v\n", v, bv)
	b := []byte("bytes")
	s := b2s(b)
	b[0] = 'B'
	fmt.Println("11", s, len(s2b("lit")), string(s2b(s)[1:3]))
	mk := map[string]int{string(b): 1}
	fmt.Println("12", mk[s], mk[b2s(b)], mk[b2s([]byte("Bytes"))])
	fmt.Println("13", math.Float32frombits(*(*uint32)(unsafe.Pointer(&pts[0].Y))), *(*float32)(unsafe.Pointer(&cols[0])) != 0)
	// walking
	xs := []int64{10, 20, 30, 40}
	sum := int64(0)
	for i := 0; i < len(xs); i++ {
		sum += *(*int64)(unsafe.Add(unsafe.Pointer(&xs[0]), uintptr(i)*unsafe.Sizeof(xs[0])))
	}
	end := unsafe.Pointer(&xs[3])
	p := (*int64)(unsafe.Add(end, -8))
	*p = 31
	fmt.Println("14", sum, xs, uintptr(end)-uintptr(unsafe.Pointer(p)), p == &xs[2])
	ap := (*[4]int64)(unsafe.Pointer(&xs[0]))
	ap[0] = 11
	as := ap[1:3:3]
	as[0] = 21
	fmt.Println("15", xs, len(ap), *ap, cap(as))
	big := (*[1 << 20]int64)(unsafe.Pointer(&xs[0]))[:4:4]
	big[3] = 41
	fmt.Println("16", xs, len(big))
	// struct field walks
	st := struct {
		a int32
		b int64
		c [3]int16
	}{1, 2, [3]int16{3, 4, 5}}
	base := unsafe.Pointer(&st)
	*(*int16)(unsafe.Add(base, unsafe.Offsetof(st.c)+2)) = 44
	*(*int64)(unsafe.Pointer(uintptr(base) + unsafe.Offsetof(st.b))) = 22
	fmt.Println("17", st.a, st.b, st.c[1], unsafe.Offsetof(st.c), unsafe.Sizeof(st), unsafe.Alignof(st.c))
	// atomics
	var c Cnt
	c.n.Store(5)
	c.m[1].v.Add(3)
	c.m[1].v.Add(3)
	pm := &c.m[1].v
	pm.CompareAndSwap(6, 60)
	fmt.Println("18", c.n.Add(^uint64(0)), c.m[0].v.Load(), c.m[1].v.Load(), pm.Swap(1), pm.Or(6), pm.And(3), pm.Load())
	var l LF
	for i := range 4 {
		l.Push(i)
	}
	for {
		v, ok := l.Pop()
		if !ok {
			break
		}
		fmt.Print(v, " ")
	}
	fmt.Println("19")
	arr := [4]int32{}
	pa := &arr[2]
	atomic.AddInt32(pa, 5)
	arr2 := arr
	atomic.AddInt32(pa, 5)
	fmt.Println("20", arr, arr2, atomic.LoadInt32(&arr[2]))
	type inner struct{ c int64 }
	type outer struct{ in [2]inner; p *inner }
	o := outer{p: &inner{}}
	atomic.AddInt64(&o.in[1].c, 2)
	atomic.AddInt64(&o.p.c, 3)
	atomic.StoreInt64(&(*o.p).c, atomic.LoadInt64(&o.p.c)*2)
	fmt.Println("21", o.in, *o.p)
	var av atomic.Value
	type cfg struct{ a [2]int; m string }
	cf := cfg{[2]int{1, 2}, "x"}
	av.Store(cf)
	cf.a[0] = 100
	g := av.Load().(cfg)
	g.a[1] = 200
	fmt.Println("22", av.Load(), g, cf)
	old := av.Swap(cf)
	cf.a[0] = 101
	fmt.Println("23", old, av.Load())
	pp := atomic.Pointer[[2]int]{}
	arx := [2]int{1, 2}
	pp.Store(&arx)
	pp.Load()[0] = 9
	oldp := pp.Swap(&[2]int{7, 7})
	fmt.Println("24", arx, oldp == &arx, *pp.Load())
	uip := atomic.Uintptr{}
	uip.Store(4)
	bo := atomic.Bool{}
	fmt.Println("25", uip.Add(1), bo.Swap(true), bo.Load())
	func() {
		defer func() { fmt.Println("26", recover()) }()
		av.Store("other type")
	}()
	func() {
		defer func() { fmt.Println("27", recover()) }()
		n := -1
		_ = unsafe.Slice(&xs[0], n)
	}()
	np := (*[2]int)(nil)
	fmt.Println("28", unsafe.Pointer(np) == nil, uintptr(unsafe.Pointer(nil)), len(unsafe.Slice(&xs[1], 3)), unsafe.Slice(&xs[1], 3))
	i32 := int32(-2)
	fmt.Println("29", *(*uint32)(unsafe.Pointer(&i32)), *(*[4]int8)(unsafe.Pointer(&i32)), *(*Color)(unsafe.Pointer(&i32)))
	col := (*RGBA)(unsafe.Pointer(&cols[0]))
	col.R = 0xEE
	c2 := *col
	c2.G = 1
	fmt.Printf("30 %x %v\n", cols[0], c2)
	m2 := [2][2]int32{{1, 2}, {3, 4}}
	row := (*[2]int32)(unsafe.Pointer(&m2[1]))
	row[0] = 33
	flat := unsafe.Slice(&m2[0][0], 4)
	flat[1] = 22
	fmt.Println("31", m2, flat)
}
