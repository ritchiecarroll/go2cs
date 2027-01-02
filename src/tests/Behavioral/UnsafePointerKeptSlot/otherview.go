package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
)

// A pointer variable read as a pointer of another type, `(**int32)(unsafe.Pointer(&x.e))` over `e *Enum`, and that pointer as a
// *unsafe.Pointer, also out of a struct as protobuf's pointer keeps it: the atomic operations store into x.e.

type Enum int32

type msg struct{ e *Enum }

type pointer struct{ p unsafe.Pointer }

func (p pointer) set(v unsafe.Pointer) { atomic.StorePointer((*unsafe.Pointer)(p.p), v) }
func (p pointer) get() unsafe.Pointer  { return atomic.LoadPointer((*unsafe.Pointer)(p.p)) }
func (p pointer) setIfNil(v unsafe.Pointer) bool {
	return atomic.CompareAndSwapPointer((*unsafe.Pointer)(p.p), nil, v)
}

func otherViews() {
	a, b, old := int32(1), int32(2), Enum(100)
	try("other view, in the call", func() any {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		was := (*Enum)(atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(vp)), unsafe.Pointer(&a)))
		now := *x.e
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(vp)), unsafe.Pointer(&a), unsafe.Pointer(&b))
		stale := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(vp)), unsafe.Pointer(&a), unsafe.Pointer(&old))
		return fmt.Sprint(*was, now, ok, stale, *x.e, **vp)
	})
	try("other view, kept, store", func() any {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		up := (*unsafe.Pointer)(unsafe.Pointer(vp))
		atomic.StorePointer(up, unsafe.Pointer(&a))
		now := *x.e
		was := (*Enum)(atomic.SwapPointer(up, unsafe.Pointer(&b)))
		return fmt.Sprint(now, *was, *x.e, **vp)
	})
	try("other view, kept, compare and swap", func() any {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		up := (*unsafe.Pointer)(unsafe.Pointer(vp))
		was := (*Enum)(atomic.SwapPointer(up, unsafe.Pointer(&a)))
		right := atomic.CompareAndSwapPointer(up, unsafe.Pointer(&a), unsafe.Pointer(&b))
		stale := atomic.CompareAndSwapPointer(up, unsafe.Pointer(&a), unsafe.Pointer(&old))
		now := *x.e
		x.e = &old
		direct := atomic.CompareAndSwapPointer(up, unsafe.Pointer(&old), unsafe.Pointer(&a))
		after := fmt.Sprint(*x.e, **vp)
		none := atomic.CompareAndSwapPointer(up, unsafe.Pointer(&a), nil)
		return fmt.Sprint(*was, right, stale, now, direct, after, none, x.e == nil, *vp == nil)
	})
	try("other view, in an unsafe.Pointer of a struct", func() any {
		x := &msg{}
		p := pointer{unsafe.Pointer(&x.e)}
		first, second := p.setIfNil(unsafe.Pointer(&old)), p.setIfNil(unsafe.Pointer(&b))
		was := *x.e
		p.set(unsafe.Pointer(&a))
		now, five := *x.e, Enum(5)
		x.e = &five
		return fmt.Sprint(first, second, was, now, *(*Enum)(p.get()))
	})
	try("other view, eight goroutines", func() any {
		x := &msg{}
		up := (*unsafe.Pointer)(unsafe.Pointer((**int32)(unsafe.Pointer(&x.e))))
		vals := make([]int32, 8)
		var wins, wrong atomic.Int32
		var wg sync.WaitGroup
		for i := range vals {
			vals[i] = int32(i + 1)
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 2000 {
					if atomic.CompareAndSwapPointer(up, nil, unsafe.Pointer(&vals[i])) {
						wins.Add(1)
						if got := x.e; got == nil || *got != Enum(i+1) {
							wrong.Add(1)
						}
						atomic.StorePointer(up, nil)
					}
				}
			}()
		}
		wg.Wait()
		return fmt.Sprint(wins.Load() > 0, wrong.Load(), x.e == nil)
	})
}
