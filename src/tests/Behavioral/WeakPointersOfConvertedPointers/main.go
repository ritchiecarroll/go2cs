// Weak pointers, cleanups and finalizers of pointers that one conversion or another made. Two weak pointers are equal when the
// pointers they were made from are, so a map keyed by them finds its entry however the pointer was spelled; and none of them,
// nor a pointer whose address was taken, keeps the object it is of. go-deadlock keeps its lock order in such a map.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"
	"weak"
)

type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}
type stringHeader struct {
	Data unsafe.Pointer
	Len  int
}
type faceWords struct{ typ, data unsafe.Pointer }
type st struct {
	name string
	seq  uint32
	in   struct{ a, b int32 }
	arr  [4]uint16
}
type mu struct {
	name string
	list []int
	m    struct {
		s  string
		mu sync.Mutex
	}
}
type small struct{ a, b int64 }

func same[T any](what string, x, y, z *T) {
	a, b, c := weak.Make(x), weak.Make(y), weak.Make(z)
	m := map[weak.Pointer[T]]int{a: 1}
	runtime.GC()
	fmt.Println(what, x == y, a == b, x == z, a == c, m[b], m[c], a.Value() == y, c.Value() == z)
	runtime.KeepAlive(x)
	runtime.KeepAlive(z)
}

func gone(what string, f func() func() bool) {
	g := f()
	r := false
	for i := 0; i < 60 && !r; i++ {
		runtime.GC()
		time.Sleep(time.Millisecond)
		r = g()
	}
	fmt.Println(what, r)
}

var sink uintptr

func taken[T any](p *T) *T { sink = uintptr(unsafe.Pointer(p)); return p }

func ends[T any](what string, mk func() *T) {
	gone(what+" weak", func() func() bool { w := weak.Make(mk()); return func() bool { return w.Value() == nil } })
	gone(what+" taken then weak", func() func() bool { w := weak.Make(taken(mk())); return func() bool { return w.Value() == nil } })
	gone(what+" weak then taken", func() func() bool {
		p := mk()
		w := weak.Make(p)
		taken(p)
		taken(w.Value())
		return func() bool { return w.Value() == nil }
	})
	gone(what+" cleanup", func() func() bool {
		d := make(chan int, 1)
		runtime.AddCleanup(taken(mk()), func(int) { d <- 1 }, 1)
		return func() bool { return len(d) == 1 }
	})
}

func final[T any](what string, mk func() *T) {
	gone(what+" finalizer", func() func() bool {
		d := make(chan int, 1)
		runtime.SetFinalizer(taken(mk()), func(*T) { d <- 1 })
		return func() bool { return len(d) == 1 }
	})
}

func main() {
	s, s2 := []int64{1, 2, 3}, []int64{1}
	str, str2 := "abc", "abd"
	var e, e2 any = 5, 6
	hs := []string{"a", "b"}
	same("slice header", (*sliceHeader)(unsafe.Pointer(&s)), (*sliceHeader)(unsafe.Pointer(&s)), (*sliceHeader)(unsafe.Pointer(&s2)))
	same("strings header", (*sliceHeader)(unsafe.Pointer(&hs)), (*sliceHeader)(unsafe.Pointer(&hs)), (*sliceHeader)(unsafe.Pointer(&s2)))
	same("string header", (*stringHeader)(unsafe.Pointer(&str)), (*stringHeader)(unsafe.Pointer(&str)), (*stringHeader)(unsafe.Pointer(&str2)))
	same("interface words", (*faceWords)(unsafe.Pointer(&e)), (*faceWords)(unsafe.Pointer(&e)), (*faceWords)(unsafe.Pointer(&e2)))
	same("header len", &(*sliceHeader)(unsafe.Pointer(&s)).Len, &(*sliceHeader)(unsafe.Pointer(&s)).Len, &(*sliceHeader)(unsafe.Pointer(&s2)).Len)
	bs, bs2 := []byte("xyz"), []byte("q")
	same("string of bytes", (*string)(unsafe.Pointer(&bs)), (*string)(unsafe.Pointer(&bs)), (*string)(unsafe.Pointer(&bs2)))
	arr, arr2 := new([4]int64), new([4]int64)
	mem := unsafe.Slice((*byte)(unsafe.Pointer(arr)), 32)
	mem2 := unsafe.Slice((*byte)(unsafe.Pointer(&arr[0])), 32)
	same("memory element", &mem[9], &mem2[9], &mem[8])
	same("memory first", &mem[0], (*byte)(unsafe.Pointer(arr)), &mem[1])
	same("array over memory", (*[2]uint32)(unsafe.Pointer(&mem[8])), (*[2]uint32)(unsafe.Pointer(&arr[1])), (*[2]uint32)(unsafe.Pointer(arr)))
	same("array of another", (*[8]uint32)(unsafe.Pointer(arr)), (*[8]uint32)(unsafe.Pointer(arr)), (*[8]uint32)(unsafe.Pointer(arr2)))
	same("struct over array", (*small)(unsafe.Pointer(arr)), (*small)(unsafe.Pointer(&arr[0])), (*small)(unsafe.Pointer(&arr[1])))
	same("field over array", &(*small)(unsafe.Pointer(arr)).b, &arr[1], &arr[0])
	same("added", (*int64)(unsafe.Add(unsafe.Pointer(arr), 8)), &arr[1], &arr[2])
	same("added, field", (*int64)(unsafe.Add(unsafe.Pointer(arr), 8)), &(*small)(unsafe.Pointer(arr)).b, &(*small)(unsafe.Pointer(arr)).a)
	same("field, added", &(*small)(unsafe.Pointer(arr2)).b, (*int64)(unsafe.Add(unsafe.Pointer(arr2), 8)), &(*small)(unsafe.Pointer(arr2)).a)
	same("element, added", &arr2[2], (*int64)(unsafe.Add(unsafe.Pointer(arr2), 16)), (*int64)(unsafe.Add(unsafe.Pointer(arr2), 24)))
	same("added elem", (*int64)(unsafe.Add(unsafe.Pointer(&s[0]), 16)), &s[2], &s[1])
	o, o2 := &st{name: "o"}, &st{name: "p"}
	seq := unsafe.Slice((*byte)(unsafe.Pointer(&o.seq)), 4)
	seq2 := unsafe.Slice((*byte)(unsafe.Pointer(&o.seq)), 4)
	same("held field element", &seq[1], &seq2[1], &seq[2])
	same("field bytes", (*[4]byte)(unsafe.Pointer(&o.seq)), (*[4]byte)(unsafe.Pointer(&o.seq)), (*[4]byte)(unsafe.Pointer(&o2.seq)))
	same("field word", (*int32)(unsafe.Pointer(&o.seq)), (*int32)(unsafe.Pointer(&o.seq)), (*int32)(unsafe.Pointer(&o2.seq)))
	same("inner view", (*int64)(unsafe.Pointer(&o.in)), (*int64)(unsafe.Pointer(&o.in.a)), (*int64)(unsafe.Pointer(&o2.in)))
	same("array field", &o.arr[2], (*uint16)(unsafe.Add(unsafe.Pointer(&o.arr), 4)), &o.arr[1])
	m, m2 := &mu{name: "m"}, &mu{name: "n"}
	same("mutex deep", (*byte)(unsafe.Pointer(&m.m.mu)), (*byte)(unsafe.Pointer(&m.m.mu)), (*byte)(unsafe.Pointer(&m2.m.mu)))
	same("struct deep", (*byte)(unsafe.Pointer(&m.m)), (*byte)(unsafe.Pointer(&m.m.s)), (*byte)(unsafe.Pointer(&m.name)))
	ms := make([]mu, 3)
	same("mutex in slice", (*byte)(unsafe.Pointer(&ms[1].m.mu)), (*byte)(unsafe.Pointer(&ms[1].m.mu)), (*byte)(unsafe.Pointer(&ms[2].m.mu)))
	same("struct in slice", (*byte)(unsafe.Pointer(&ms[1])), (*byte)(unsafe.Pointer(&ms[1].name)), (*byte)(unsafe.Pointer(&ms[2])))
	same("func", (*unsafe.Pointer)(unsafe.Pointer(&m.name)), (*unsafe.Pointer)(unsafe.Pointer(&m.name)), (*unsafe.Pointer)(unsafe.Pointer(&m2.name)))

	ends("int64", func() *int64 { p := new(int64); *p = 5; return p })
	ends("struct", func() *small { return &small{1, 2} })
	ends("array", func() *[4]int64 { return &[4]int64{1} })
	ends("element", func() *int64 { return &make([]int64, 9)[3] })
	ends("array of slice", func() *[4]int64 { return (*[4]int64)(make([]int64, 9)) })
	ends("struct element", func() *small { return &make([]small, 9)[3] })
	ends("field of element", func() *int64 { return &make([]small, 9)[3].b })
	ends("array in struct", func() *[4]uint16 { return &(&st{name: "x"}).arr })
	ends("element in struct", func() *uint16 { return &(&st{name: "x"}).arr[1] })
	ends("field", func() *uint32 { return &(&st{name: "x"}).seq })
	ends("struct view", func() *small { return (*small)(unsafe.Pointer(&[4]int64{1})) })
	ends("array view", func() *[4]uint32 { return (*[4]uint32)(unsafe.Pointer(&[4]int64{1})) })
	ends("memory element", func() *byte { return &unsafe.Slice((*byte)(unsafe.Pointer(&[4]int64{1})), 9)[5] })
	ends("held field element", func() *byte { return &unsafe.Slice((*byte)(unsafe.Pointer(&(&st{name: "x"}).seq)), 4)[1] })
	ends("added", func() *int64 { return (*int64)(unsafe.Add(unsafe.Pointer(&[4]int64{1}), 8)) })
	ends("view of view", func() *int32 { return (*int32)(unsafe.Pointer(&(*small)(unsafe.Pointer(&[4]int64{1})).b)) })
	final("array", func() *[4]int64 { return &[4]int64{1} })
	final("element", func() *int64 { return &make([]int64, 9)[0] })
	final("struct", func() *small { return &small{1, 2} })
	final("struct view", func() *small { return (*small)(unsafe.Pointer(&[4]int64{1})) })
	final("array of slice", func() *[4]int64 { return (*[4]int64)(make([]int64, 9)) })
	final("rec", func() *st { return &st{name: "x"} })

	gone("finalizer reads", func() func() bool {
		d := make(chan int64, 1)
		a := &[4]int64{1, 2, 3, 4}
		taken(a)
		runtime.SetFinalizer(a, func(a *[4]int64) { a[1]++; d <- a[1] + a[3] })
		return func() bool { return len(d) == 1 && <-d == 7 }
	})

	var wg sync.WaitGroup
	made := make([]weak.Pointer[byte], 64)
	for i := range made {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				made[i] = weak.Make((*byte)(unsafe.Pointer(arr)))
			}
		}()
	}
	wg.Wait()
	n := 0
	for _, w := range made {
		if w == made[0] && w.Value() == (*byte)(unsafe.Pointer(&arr[0])) {
			n++
		}
	}
	fmt.Println("many", n)
	equalPointers()
	assignedArrays()
	objectsThatLive()
	movedPointers()
	runtime.KeepAlive(ms)
	runtime.KeepAlive(o2)
	runtime.KeepAlive(m2)
}
