// The stores Known issues says do not reach the field: each one, and then the next use.
package main

import (
	"fmt"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }

type Enum int32
type sub struct{ id int64 }
type msg struct {
	e    *Enum
	subs []*sub
	es   []Enum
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
	try("01 range target", func() {
		x := &msg{}
		vp := (**int32)(unsafe.Pointer(&x.e))
		for _, *vp = range []*int32{&a, &b} {
		}
		fmt.Println("01 after the range", *x.e)
		fmt.Println("01 next use", **vp)
	})
	try("02 select target", func() {
		x := &msg{}
		vp := (**int32)(unsafe.Pointer(&x.e))
		ch := make(chan *int32, 1)
		ch <- &b
		select {
		case *vp = <-ch:
		}
		fmt.Println("02 after the select", *x.e)
		fmt.Println("02 next use", **vp)
	})
	try("03 an element of the pointer slice", func() {
		x := &msg{subs: []*sub{{1}, {2}}}
		sp := (*[]pointer)(unsafe.Pointer(&x.subs))
		(*sp)[0] = pointer{unsafe.Pointer(&sub{10})}
		fmt.Println("03 after the store", x.subs[0].id)
		fmt.Println("03 next load", (*sub)((*sp)[0].p).id, len(*sp))
	})
	try("04 copy into the pointer slice", func() {
		x := &msg{subs: []*sub{{1}, {2}}}
		sp := (*[]pointer)(unsafe.Pointer(&x.subs))
		n := copy(*sp, []pointer{{unsafe.Pointer(&sub{20})}})
		fmt.Println("04 after the copy", n, x.subs[0].id)
		fmt.Println("04 next load", (*sub)((*sp)[0].p).id)
	})
	try("05 an element through a kept copy of the slice", func() {
		x := &msg{subs: []*sub{{1}, {2}}}
		s := *(*[]pointer)(unsafe.Pointer(&x.subs))
		s[1] = pointer{unsafe.Pointer(&sub{30})}
		fmt.Println("05 after the store", x.subs[1].id)
		fmt.Println("05 next load", (*sub)((*(*[]pointer)(unsafe.Pointer(&x.subs)))[1].p).id)
	})
	try("06 the element's own field through the loaded pointer", func() {
		x := &msg{subs: []*sub{{1}, {2}}}
		s := *(*[]pointer)(unsafe.Pointer(&x.subs))
		(*sub)(s[1].p).id = 40
		fmt.Println("06", x.subs[1].id)
	})
	try("07 the first word of a slice stored alone", func() {
		x := &msg{es: []Enum{1}}
		*(*unsafe.Pointer)(unsafe.Pointer(&x.es)) = nil
		fmt.Println("07 after the store", len(x.es))
	})
	try("08 an op-assign and an increment through the view", func() {
		x := &msg{}
		e := Enum(5)
		x.e = &e
		vp := (**int32)(unsafe.Pointer(&x.e))
		**vp += 10
		**vp++
		(**vp)--
		**vp <<= 1
		fmt.Println("08", e, *x.e)
	})
	try("09 a pointer to the view pointer", func() {
		x := &msg{}
		vp := (**int32)(unsafe.Pointer(&x.e))
		vpp := &vp
		**vpp = &a
		fmt.Println("09", *x.e)
		f := func(q **int32) { *q = &b }
		f(*vpp)
		fmt.Println("09", *x.e)
		g := func() **int32 { return vp }
		*g() = &a
		fmt.Println("09", *x.e)
		arr := [1]**int32{vp}
		*arr[0] = &b
		m := map[string]**int32{"k": vp}
		fmt.Println("09", *x.e)
		*m["k"] = &a
		fmt.Println("09", *x.e)
		st := struct{ p **int32 }{vp}
		*st.p = &b
		fmt.Println("09", *x.e)
		var i any = vp
		*i.(**int32) = &a
		fmt.Println("09", *x.e)
	})
}
