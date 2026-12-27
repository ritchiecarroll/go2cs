package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
	"weak"
)

type node struct {
	n    int
	data [32]byte
	next *node
}
type flat struct {
	a int32
	b [6]int16
	c float64
}

func gc() {
	for range 3 {
		runtime.GC()
		time.Sleep(3 * time.Millisecond)
	}
}

func main() {
	// Many pointers to elements of one slice, their numbers taken at once.
	b := make([]int64, 64)
	var wg sync.WaitGroup
	var off atomic.Int64
	base := uintptr(unsafe.Pointer(&b[0]))
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 200 {
				k := (i*31 + j) % len(b)
				u := uintptr(unsafe.Pointer(&b[k]))
				if u-base != uintptr(k)*8 {
					off.Add(1)
				}
				atomic.AddInt64((*int64)(unsafe.Pointer(&b[k])), 1)
				if j%50 == 0 {
					runtime.GC()
				}
			}
		}()
	}
	wg.Wait()
	sum := int64(0)
	for _, v := range b {
		sum += v
	}
	fmt.Println(off.Load(), sum)
	runtime.KeepAlive(b)

	// A field's number and its struct's, across collections, with writes by both ways.
	f := &flat{a: 1, c: 2.5}
	pb := &f.b[3]
	for i := range 20 {
		*(*int16)(unsafe.Add(unsafe.Pointer(f), unsafe.Offsetof(f.b)+6)) = int16(i)
		runtime.GC()
		*pb += 100
	}
	fmt.Println(*f, uintptr(unsafe.Pointer(pb))-uintptr(unsafe.Pointer(f)))

	// A pinned object is not finalized while it is pinned, and is after.
	var fin atomic.Int32
	var pin runtime.Pinner
	w := func() weak.Pointer[flat] {
		x := &flat{a: 5}
		runtime.SetFinalizer(x, func(*flat) { fin.Add(1) })
		pin.Pin(x)
		return weak.Make(x)
	}()
	gc()
	fmt.Println("pinned", fin.Load(), w.Value() != nil && w.Value().a == 5)
	pin.Unpin()
	gc()
	fmt.Println("unpinned", fin.Load(), w.Value() == nil)

	// The number of a pointer to an object with references, and a list that a finalizer ends.
	var ends atomic.Int32
	func() {
		var head *node
		for i := range 10 {
			head = &node{n: i, next: head}
			runtime.AddCleanup(head, func(k int) { ends.Add(int32(k)) }, i)
		}
		u := uintptr(unsafe.Pointer(head))
		v := uintptr(unsafe.Pointer(&head.data[0]))
		fmt.Println(v-u, uintptr(unsafe.Pointer(&head.next))-u)
	}()
	gc()
	fmt.Println("cleanups", ends.Load())

	// Two weak pointers to one object, one made through a field.
	n := &node{n: 3}
	w1, w2, w3 := weak.Make(n), weak.Make(n), weak.Make(&n.n)
	gc()
	fmt.Println(w1 == w2, w1.Value() == n, *w3.Value())
	runtime.KeepAlive(n)
	n = nil
}
