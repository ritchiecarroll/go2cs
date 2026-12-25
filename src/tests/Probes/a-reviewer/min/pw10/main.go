// Stores through a viewed pointer that are not a plain *p = v: a generic helper of the same package, the comma-ok
// forms, a multi-value call, an atomic store over the view pointer, a method value, a goroutine.
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }
type Enum int32
type sub struct{ id int64 }
type msg struct {
	e    *Enum
	e2   *Enum
	subs []*sub
}

func setT[T any](p *T, v T)     { *p = v }
func swapT[T any](a, b *T)      { *a, *b = *b, *a }
func appT[T any](sp *[]T, v T)  { *sp = append(*sp, v) }
func zeroT[T any](p *T)         { var z T; *p = z }
func two() (*int32, int)        { v := int32(22); return &v, 2 }
func plain(p **int32, v *int32) { *p = v }

type setter struct{ vp **int32 }

func (s setter) set(v *int32) { *s.vp = v }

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
	try("01 a generic set", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		setT(vp, &a)
		fmt.Println("01 the field", *x.e)
		fmt.Println("01 the view", **vp)
	})
	try("02 a generic swap", func() {
		e2 := Enum(200)
		x := &msg{e: &old, e2: &e2}
		swapT((**int32)(unsafe.Pointer(&x.e)), (**int32)(unsafe.Pointer(&x.e2)))
		fmt.Println("02 the fields", *x.e, *x.e2)
	})
	try("03 a generic zero", func() {
		x := &msg{e: &old}
		zeroT((**int32)(unsafe.Pointer(&x.e)))
		fmt.Println("03 the field", x.e == nil)
	})
	try("04 a generic append", func() {
		x := &msg{subs: []*sub{{1}}}
		sp := (*[]pointer)(unsafe.Pointer(&x.subs))
		appT(sp, pointer{unsafe.Pointer(&sub{2})})
		fmt.Println("04 the field", len(x.subs))
		fmt.Println("04 the view", len(*sp))
	})
	try("05 comma-ok forms and a call of two results", func() {
		x := &msg{}
		vp := (**int32)(unsafe.Pointer(&x.e))
		m := map[string]*int32{"k": &a}
		var ok bool
		*vp, ok = m["k"]
		fmt.Println("05 map", *x.e, ok)
		var i any = &b
		*vp, ok = i.(*int32)
		fmt.Println("05 assertion", *x.e, ok)
		ch := make(chan *int32, 1)
		ch <- &a
		*vp, ok = <-ch
		fmt.Println("05 receive", *x.e, ok)
		var n int
		*vp, n = two()
		fmt.Println("05 call", *x.e, n)
		*vp = <-func() chan *int32 { c := make(chan *int32, 1); c <- &b; return c }()
		fmt.Println("05 plain receive", *x.e)
	})
	try("06 an atomic store over the view pointer", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(vp)), unsafe.Pointer(&a))
		fmt.Println("06 the field", *x.e)
		got := (*int32)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(vp))))
		fmt.Println("06 loaded", *got, got == &a)
	})
	try("07 a method value, a func value, defer and go", func() {
		x := &msg{e: &old}
		vp := (**int32)(unsafe.Pointer(&x.e))
		s := setter{vp}
		f := s.set
		f(&a)
		fmt.Println("07 method value", *x.e)
		g := plain
		g(vp, &b)
		fmt.Println("07 func value", *x.e)
		func() {
			defer plain(vp, &a)
		}()
		fmt.Println("07 defer", *x.e)
		done := make(chan bool)
		go func() { *vp = &b; done <- true }()
		<-done
		fmt.Println("07 go", *x.e)
	})
}
