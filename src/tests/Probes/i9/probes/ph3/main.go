package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

type Namer interface{ Name() string }
type Other interface{ Name() string; Two() int }
type S struct {
	a, b int
	in   In
	arr  [4]int
	strs [3]string
	rows [2][3]int
}
type In struct{ x, y int }

func (i *In) Name() string { return "in" }
func (i *In) Two() int     { return 2 }

type A4 [4]int

func (a *A4) Name() string { return "a4" }
func (a *A4) Two() int     { return 4 }

type Exp struct {
	A  int
	In In
}
type rec struct {
	p *int
	n int
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name+": panic:", r)
		}
	}()
	fmt.Println(name + ": " + f())
}

// every spelling of one pointer must be one key; the count is the map's length after storing under each
func one(keys ...any) string {
	m := map[any]int{}
	var s sync.Map
	eq, hit, load := 0, 0, 0
	for _, k := range keys {
		m[k]++
		s.Store(k, 1)
	}
	for i, k := range keys {
		if m[k] > 0 {
			hit++
		}
		if _, ok := s.Load(k); ok {
			load++
		}
		for _, q := range keys[i:] {
			if k == q {
				eq++
			}
		}
	}
	n := 0
	s.Range(func(k, v any) bool { n++; return true })
	return fmt.Sprint(len(m), n, hit, load, eq, len(keys))
}

func keys() {
	s := &S{}
	sl := []In{{1, 1}, {2, 2}, {3, 3}}
	ints := []int{1, 2, 3, 4, 5, 6}
	try("variable", func() string { k := 5; p := &k; return one(p, &k, (*int)(unsafe.Pointer(p)), (*int)(unsafe.Pointer(uintptr(unsafe.Pointer(p))))) })
	try("variable, unsafe", func() string { k := 5; return one(unsafe.Pointer(&k), unsafe.Pointer(uintptr(unsafe.Pointer(&k))), unsafe.Add(unsafe.Pointer(&k), 0)) })
	try("typed beside unsafe", func() string { k := 5; return one(&k, unsafe.Pointer(&k)) })
	try("struct and first field", func() string { return one(s, &s.a) + " " + one(unsafe.Pointer(s), unsafe.Pointer(&s.a)) })
	try("field", func() string { return one(&s.b, &s.b, (*int)(unsafe.Add(unsafe.Pointer(s), 8)), (*int)(unsafe.Pointer(&s.b))) })
	try("inner struct", func() string { p := &s.in; return one(p, &s.in, (*In)(unsafe.Add(unsafe.Pointer(s), 16)), (*In)(unsafe.Pointer(&s.in.x))) })
	try("inner field two ways", func() string { p := &s.in; return one(&p.y, &s.in.y, (*int)(unsafe.Add(unsafe.Pointer(p), 8))) })
	try("element", func() string { return one(&ints[2], &ints[1:][1], (*int)(unsafe.Add(unsafe.Pointer(&ints[0]), 16)), (*int)(unsafe.Add(unsafe.Pointer(&ints[4]), -16)), &unsafe.Slice(&ints[1], 3)[1], unsafe.SliceData(ints[2:])) })
	try("struct element", func() string { return one(&sl[1], &sl[1:][0], (*In)(unsafe.Add(unsafe.Pointer(&sl[0]), 16)), (*In)(unsafe.Pointer(&sl[1].x))) })
	try("element field", func() string { p := &sl[1]; return one(&p.y, &sl[1].y, (*int)(unsafe.Add(unsafe.Pointer(&sl[0]), 24))) })
	try("array", func() string { a := [4]int{}; p := &a; return one(p, &a, (*[4]int)(a[:]), (*[4]int)(unsafe.Pointer(&a[0])), (*[4]int)(unsafe.Pointer(p))) })
	try("array field", func() string { return one(&s.arr, (*[4]int)(s.arr[:]), (*[4]int)(unsafe.Add(unsafe.Pointer(s), 32)), (*[4]int)(unsafe.Pointer(&s.arr[0]))) })
	try("window", func() string { return one((*[2]int)(ints[2:]), (*[2]int)(ints[1:][1:4]), (*[2]int)(unsafe.Pointer(&ints[2]))) })
	try("row", func() string { return one(&s.rows[1], (*[3]int)(s.rows[1][:])) })
	try("array of strings", func() string { return one(&s.strs, (*[3]string)(s.strs[:])) + " " + one(&s.strs[0], &s.strs[:][0]) })
	try("adapter", func() string { var n Namer = &s.in; var o Other = &s.in; var n2 Namer = o; return one(n, o, n2, &s.in, any(n).(Other)) })
	try("adapter element", func() string { var n Namer = &sl[1]; var o Other = &sl[1:][0]; return one(n, o, &sl[1], n.(*In), o.(Namer)) })
	try("adapter defined array", func() string { a := A4{}; var n Namer = &a; var o Other = (*A4)(a[:]); return one(n, o, &a, (*A4)(a[:])) })
	try("reflect", func() string { x := &Exp{}; v := reflect.ValueOf(x).Elem(); return one(&x.In, v.Field(1).Addr().Interface(), v.Field(1).Addr().Interface().(Namer)) + " " + one(&ints[2], reflect.ValueOf(ints).Index(2).Addr().Interface()) })
	try("different", func() string {
		m := map[any]int{}
		a, b := [4]int{}, [4]int{}
		for _, k := range []any{&ints[0], &ints[1], &s.a, &s.b, &s.in, &s.in.x, &a, &b, (*[2]int)(ints[0:]), (*[2]int)(ints[1:]), (*[3]int)(ints[0:]), &sl[0], &sl[1], unsafe.Pointer(&ints[0]), uintptr(unsafe.Pointer(&ints[0]))} {
			m[k]++
		}
		return fmt.Sprint(len(m))
	})
	try("inside keys", func() string {
		m := map[rec]int{{&ints[2], 1}: 1}
		m[rec{(*int)(unsafe.Add(unsafe.Pointer(&ints[0]), 16)), 1}]++
		w := map[[1]any]int{{&s.in}: 1}
		w[[1]any{Namer(&s.in)}]++
		return fmt.Sprint(len(m), len(w))
	})
	try("stable while changing", func() string {
		m := map[*[4]int]int{&s.arr: 1}
		n := map[*In]int{&s.in: 1}
		var z A4
		q := map[any]int{&z: 1}
		s.arr = [4]int{9, 9, 9, 9}
		*s = S{a: 3}
		z = A4{1, 2}
		runtime.GC()
		return fmt.Sprint(m[&s.arr], n[&s.in], q[&z], m[(*[4]int)(s.arr[:])])
	})
	try("zero size", func() string { a, b := new(struct{}), new(struct{}); m := map[*struct{}]int{a: 1, b: 2}; var e [0]int; x, y := &e, &e; return fmt.Sprint(len(m) <= 2, x == y) })
	try("nil", func() string { var p *[4]int; var q *In; var n Namer = q; m := map[any]int{p: 1, q: 2, nil: 3}; m[n]++; return fmt.Sprint(len(m), m[(*In)(nil)], p == nil, n == nil) })
}

func walks() {
	try("walk", func() string {
		a := make([]int, 100)
		n := 0
		for p, e := &a[0], &a[99]; p != e; p = (*int)(unsafe.Add(unsafe.Pointer(p), 8)) {
			*p = n
			n++
		}
		return fmt.Sprint(n, a[98], a[99])
	})
	try("lifetime", func() string {
		var freed atomic.Int32
		keep := map[unsafe.Pointer]bool{}
		mk := func(i int) {
			b := new([256]int)
			b[7] = i
			runtime.SetFinalizer(b, func(*[256]int) { freed.Add(1) })
			p := unsafe.Pointer(b)
			for j := 0; j < 200; j++ {
				p = unsafe.Add(p, 8)
				if (*int)(p) == &b[7] && *(*int)(p) != i {
					panic("moved")
				}
			}
			if i%10 == 0 {
				keep[p] = true
			}
		}
		for i := 0; i < 100; i++ {
			mk(i)
		}
		for i := 0; i < 40 && freed.Load() < 88; i++ {
			runtime.GC()
			runtime.Gosched()
		}
		x := freed.Load()
		k := len(keep)
		clear(keep)
		for i := 0; i < 40 && freed.Load() < 98; i++ {
			runtime.GC()
			runtime.Gosched()
		}
		return fmt.Sprint(x >= 85 && x <= 90, k, freed.Load() >= 95)
	})
	try("held through a moved pointer", func() string {
		var p unsafe.Pointer
		func() { b := &[8]int{1, 2, 3, 4, 5, 6, 7, 8}; p = unsafe.Add(unsafe.Pointer(b), 40) }()
		for i := 0; i < 10; i++ {
			runtime.GC()
			_ = make([]int, 1<<12)
		}
		return fmt.Sprint(*(*int)(p))
	})
	var m0, m1 runtime.MemStats
	buf := make([]uint64, 4096)
	runtime.GC()
	runtime.ReadMemStats(&m0)
	p := unsafe.Pointer(&buf[0])
	hits := 0
	for i := 0; i < 1000000; i++ {
		p = unsafe.Add(p, 8)
		if i%4095 == 4094 {
			p = unsafe.Pointer(&buf[0])
		}
		if (*uint64)(p) == &buf[0] {
			hits++
		}
	}
	runtime.ReadMemStats(&m1)
	println("MEM loop with compare, bytes per step", (m1.TotalAlloc-m0.TotalAlloc)/1000000, "live growth KB", (int64(m1.HeapAlloc)-int64(m0.HeapAlloc))/1024)
	runtime.GC()
	runtime.ReadMemStats(&m1)
	println("MEM after a collection, live growth KB", (int64(m1.HeapAlloc)-int64(m0.HeapAlloc))/1024)
	fmt.Println("loop hits:", hits)
}

func main() {
	keys()
	walks()
}
