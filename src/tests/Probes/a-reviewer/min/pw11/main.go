// Stores through a viewed pointer by the roads a warning at a generic call may not see, the right-hand sides that are
// rendered as pointers, and the three atomics over the view pointer.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
)

type Enum int32
type msg struct {
	e  *Enum
	e2 *Enum
	es []Enum
}

func setT[T any](p *T, v T) { *p = v }

type holder[T any] struct{ p *T }

func (h holder[T]) set(v T)                              { *h.p = v }
func setIn[T any](h holder[T], v T)                      { *h.p = v }
func viaPlain(p **int32, v *int32)                       { setT(p, v) }
func apply(f func(**int32, *int32), p **int32, v *int32) { f(p, v) }

type ptrOf[E any] interface{ ~*E }

func setP[P ptrOf[E], E any](p *P, v P) { *p = v }

func named(p **int32) (r *int32) {
	v := int32(41)
	r = &v
	*p = r
	return
}

func (e *Enum) into(p **Enum) { *p = e }

func paren(p **int32, v *int32) { *p = (v) }

func either(p **int32, v, w *int32, first bool) {
	if first {
		*p = v
	} else {
		*p = w
	}
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	a, b := int32(1), int32(2)
	old := Enum(100)
	try("01 a generic function held in a variable", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		var f func(**int32, *int32) = setT
		f(vp, &a)
		fmt.Println("01 the field", *x.e)
		fmt.Println("01 the view", **vp)
	})
	try("02 a generic struct that holds the pointer", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		holder[*int32]{vp}.set(&a)
		fmt.Println("02 the field", *x.e)
		setIn(holder[*int32]{p: vp}, &b)
		fmt.Println("02 the field", *x.e)
		fmt.Println("02 the view", **vp)
	})
	try("03 a plain function that calls the generic one", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		viaPlain(vp, &a)
		fmt.Println("03 the field", *x.e)
		fmt.Println("03 the view", **vp)
	})
	try("04 a generic function handed to a plain one", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		apply(setT[*int32], vp, &a)
		fmt.Println("04 the field", *x.e)
		fmt.Println("04 the view", **vp)
	})
	try("05 a generic function over a pointer constraint", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		setP(vp, &a)
		fmt.Println("05 the field", *x.e)
		fmt.Println("05 the view", **vp)
	})
	try("06 a named result, a receiver, parentheses, two parameters", func() {
		x := &msg{}
		vp := (**int32)(unsafe.Pointer(&x.e))
		r := named(vp)
		fmt.Println("06 named result", *x.e, (*int32)(unsafe.Pointer(x.e)) == r)
		e := Enum(7)
		e.into(&x.e2)
		fmt.Println("06 receiver", *x.e2)
		paren(vp, &a)
		fmt.Println("06 parentheses", *x.e)
		either(vp, &a, &b, false)
		fmt.Println("06 second of two", *x.e)
		either(vp, &a, &b, true)
		fmt.Println("06 first of two", *x.e)
	})
	try("07 a range variable, a captured variable, a field, a call, nil", func() {
		x := &msg{}
		vp := (**int32)(unsafe.Pointer(&x.e))
		c := int32(3)
		for _, p := range []*int32{&a, &b, &c} {
			*vp = p
		}
		fmt.Println("07 range", *x.e)
		q := &a
		func() { *vp = q }()
		fmt.Println("07 captured", *x.e)
		box := struct{ p *int32 }{&b}
		*vp = box.p
		fmt.Println("07 field", *x.e)
		*vp = func() *int32 { return &c }()
		fmt.Println("07 call", *x.e)
		*vp = nil
		fmt.Println("07 nil", x.e == nil)
		wp := (**int32)(unsafe.Pointer(&x.e2))
		*wp = &a
		*vp = *wp
		fmt.Println("07 from another view", *x.e, x.e == x.e2)
	})
	try("08 swap and compare-and-swap over the view pointer", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		up := (*unsafe.Pointer)(unsafe.Pointer(vp))
		was := (*Enum)(atomic.SwapPointer(up, unsafe.Pointer(&a)))
		fmt.Println("08 swap", *was, *x.e)
		ok := atomic.CompareAndSwapPointer(up, unsafe.Pointer(&a), unsafe.Pointer(&b))
		fmt.Println("08 cas with the right old", ok, *x.e)
		ok = atomic.CompareAndSwapPointer(up, unsafe.Pointer(&a), unsafe.Pointer(&old))
		fmt.Println("08 cas with a stale old", ok, *x.e)
		x.e = &old
		ok = atomic.CompareAndSwapPointer(up, unsafe.Pointer(&old), unsafe.Pointer(&a))
		fmt.Println("08 cas after a direct store", ok, *x.e, **vp)
		ok = atomic.CompareAndSwapPointer(up, unsafe.Pointer(&a), nil)
		fmt.Println("08 cas to nil", ok, x.e == nil, *vp == nil)
	})
	try("09 compare-and-swap on eight goroutines", func() {
		x := &msg{}
		up := (*unsafe.Pointer)(unsafe.Pointer((**int32)(unsafe.Pointer(&x.e))))
		vals := make([]int32, 8)
		var wins atomic.Int32
		var wg sync.WaitGroup
		for i := range vals {
			vals[i] = int32(i + 1)
			wg.Add(1)
			go func() {
				defer wg.Done()
				for n := 0; n < 2000; n++ {
					if atomic.CompareAndSwapPointer(up, nil, unsafe.Pointer(&vals[i])) {
						wins.Add(1)
						if got := x.e; got == nil || *got != Enum(i+1) {
							panic("the field does not hold the winner's pointer")
						}
						atomic.StorePointer(up, nil)
					}
				}
			}()
		}
		wg.Wait()
		fmt.Println("09 done", wins.Load() > 0, x.e == nil)
	})
}
