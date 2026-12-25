package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type S struct {
	n    atomic.Int64
	arr  [2]atomic.Uint32
	p    atomic.Pointer[[3]int]
	b    atomic.Bool
	up   atomic.Uintptr
	raw  [3]int64
	inner struct {
		c atomic.Int32
		u uint32
	}
}
type G[T any] struct {
	v atomic.Pointer[T]
	n atomic.Int32
}

func (g *G[T]) Put(t T)   { g.v.Store(&t); g.n.Add(1) }
func (g *G[T]) Get() T { return *g.v.Load() }

type E struct {
	atomic.Int64
	name string
}
type N int32
type T struct {
	a uint8
	b uint8
	c uint16
	d uint32
}

func main() {
	s := &S{}
	s.raw[1] = 4
	fmt.Println("01", atomic.AddInt64(&s.raw[1], 3), s.raw, atomic.LoadInt64(&s.raw[1]))
	p := &s.raw[2]
	atomic.StoreInt64(p, 9)
	fmt.Println("02", s.raw, atomic.CompareAndSwapInt64(p, 8, 1), atomic.CompareAndSwapInt64(p, 9, 1), s.raw)
	pa := &s.arr[1]
	pa.Store(5)
	pa.Add(^uint32(0))
	fmt.Println("03", s.arr[1].Load(), s.arr[0].Load(), pa.Swap(1), s.arr[1].Load())
	s.inner.c.Add(-2)
	atomic.AddUint32(&s.inner.u, ^uint32(1))
	fmt.Println("04", s.inner.c.Load(), s.inner.u, atomic.AndUint32(&s.inner.u, 0xff), s.inner.u)
	t := [3]int{1, 2, 3}
	s.p.Store(&t)
	t[0] = 9
	s.p.Load()[1] = 8
	fmt.Println("05", *s.p.Load(), t, s.p.Load() == &t)
	old := s.p.Swap(&[3]int{4})
	fmt.Println("06", *old, *s.p.Load(), old == &t, s.p.CompareAndSwap(old, &t), s.p.CompareAndSwap(s.p.Load(), nil), s.p.Load())
	var g G[[2]string]
	v := [2]string{"a", "b"}
	g.Put(v)
	v[0] = "z"
	w := g.Get()
	w[1] = "y"
	fmt.Println("07", g.Get(), v, w, g.n.Load())
	es := make([]E, 3)
	for i := range es {
		es[i].Add(int64(i))
		es[i].name = fmt.Sprint(i)
	}
	pe := &es[2]
	pe.Store(77)
	fmt.Println("08", es[1].Load(), es[2].Load(), pe.name)
	mp := map[string]*E{"x": pe}
	mp["x"].Add(1)
	fmt.Println("09", es[2].Load())
	f := es[1].Add
	f(10)
	fmt.Println("10", f(1), es[1].Load())
	var n N = 3
	fmt.Println("11", atomic.AddInt32((*int32)(&n), 4), n)
	var av atomic.Value
	av.Store([]int{1, 2})
	av.Load().([]int)[0] = 5
	fmt.Println("12", av.Load(), av.Swap([]int{3}), av.Load())
	func() {
		defer func() { fmt.Println("13", recover()) }()
		av.Store("x")
	}()
	func() {
		defer func() { fmt.Println("14", recover()) }()
		av.Store(nil)
	}()
	var u32 [4]uint32
	for i := range u32 {
		atomic.StoreUint32(&u32[i], uint32(i)<<30)
	}
	sl := u32[1:3]
	fmt.Println("15", u32, atomic.AddUint32(&sl[1], 1<<31), u32, atomic.LoadUint32(&sl[0]))
	var i32 int32 = 1<<31 - 1
	fmt.Println("16", atomic.AddInt32(&i32, 1), i32, atomic.OrInt32(&i32, 7), i32)
	var up atomic.Uintptr
	up.Store(5)
	fmt.Println("17", up.Add(^uintptr(0)), up.Load(), up.CompareAndSwap(4, 6), up.Load())
	x := T{1, 2, 3, 4}
	px := unsafe.Pointer(&x)
	fmt.Println("18", *(*uint8)(unsafe.Add(px, 1)), *(*uint16)(unsafe.Add(px, 2)), *(*uint32)(unsafe.Add(px, unsafe.Offsetof(x.d))))
	fmt.Printf("19 %x\n", *(*uint64)(px))
	*(*uint16)(px) = 0x0a0b
	fmt.Println("20", x)
	y := *(*T)(unsafe.Pointer(&[]uint64{0x0000000500040302}[0]))
	fmt.Println("21", y)
	xs := []T{{1, 1, 1, 1}, {2, 2, 2, 2}}
	q := (*T)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(xs)), unsafe.Sizeof(xs[0])))
	q.d = 50
	xs[1].c = 60
	fmt.Println("22", xs, *q)
	e := unsafe.Pointer(uintptr(unsafe.Pointer(&xs[1])) - unsafe.Sizeof(T{}))
	(*T)(e).a = 99
	fmt.Println("23", xs[0], (*T)(e) == &xs[0])
	fl := []float64{1, 2, 3}
	bits := *(*uint64)(unsafe.Pointer(&fl[1]))
	*(*uint64)(unsafe.Pointer(&fl[2])) = bits
	fmt.Println("24", fl)
	i := 300
	fmt.Println("25", *(*byte)(unsafe.Pointer(&i)), *(*[2]byte)(unsafe.Pointer(&i)))
	*(*byte)(unsafe.Pointer(&i)) = 0
	fmt.Println("26", i)
	type Hd struct{ a, b int32 }
	big := []int32{1, 2, 3, 4}
	hh := (*Hd)(unsafe.Pointer(&big[2]))
	hh.b = 40
	fmt.Println("27", big, *hh)
	str := "hello"
	fmt.Println("28", *(*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(str)), 1)), unsafe.String(unsafe.StringData(str[1:]), 3))
	bt := []byte("abcdefgh")
	fmt.Println("29", *(*uint32)(unsafe.Pointer(&bt[4])) == 0x68676665, *(*string)(unsafe.Pointer(&bt)))
	a2 := [2][2]uint16{{1, 2}, {3, 4}}
	fmt.Println("30", unsafe.Offsetof(s.arr), unsafe.Sizeof(a2), unsafe.Sizeof(s.inner), unsafe.Alignof(x), unsafe.Offsetof(s.inner), unsafe.Offsetof(s.inner.u))
	fmt.Println("31", *(*uint32)(unsafe.Pointer(&a2[1])))
	type Un struct {
		k uint32
		v [8]byte
	}
	un := Un{k: 1}
	*(*uint64)(unsafe.Pointer(&un.v[0])) = 0x0102030405060708
	fmt.Println("32", un)
	*(*uint32)(unsafe.Pointer(&un.v[4])) = 0
	fmt.Println("33", un.v, *(*float64)(unsafe.Pointer(&un.v)))
}
