// Optional scalar fields read through a pointer of another pointer type, the way protobuf's pointer type does:
// has, get, set, clear, merge, swap, over a field, a nested field, an array element, a slice element and a local.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }

func (p pointer) Apply(f uintptr) pointer { return pointer{p: unsafe.Pointer(uintptr(p.p) + f)} }
func (p pointer) Int32Ptr() **int32       { return (**int32)(p.p) }
func (p pointer) Int64Ptr() **int64       { return (**int64)(p.p) }
func (p pointer) Uint32Ptr() **uint32     { return (**uint32)(p.p) }
func (p pointer) BoolPtr() **bool         { return (**bool)(p.p) }
func (p pointer) Float64Ptr() **float64   { return (**float64)(p.p) }
func (p pointer) StringPtr() **string     { return (**string)(p.p) }
func (p pointer) Int32() *int32           { return (*int32)(p.p) }
func (p pointer) String() *string         { return (*string)(p.p) }
func (p pointer) Bool() *bool             { return (*bool)(p.p) }

type Enum int32
type Dur int64
type U uint32
type Flag bool
type F float64
type Name string

type inner struct {
	pad int8
	e   *Enum
	d   *Dur
}

type msg struct {
	state int32
	e     *Enum
	e2    *Enum
	pi    *int32
	d     *Dur
	u     *U
	fl    *Flag
	f     *F
	n     *Name
	ps    *string
	ev    Enum
	nv    Name
	fv    Flag
	in    inner
	arr   [3]*Enum
	sl    []*Enum
	ip    *inner
}

func off(name string) uintptr {
	f, _ := reflect.TypeOf(msg{}).FieldByName(name)
	return f.Offset
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func has(vp **int32) bool     { return *vp != nil }
func get(vp **int32) int32    { return **vp }
func set(vp **int32, v int32) { *vp = &v }
func clearp(vp **int32)       { *vp = nil }
func merge(dst, src **int32) {
	if *src != nil {
		v := **src
		*dst = &v
	}
}
func swap(a, b **int32) { *a, *b = *b, *a }

func main() {
	x := &msg{}
	p := pointer{unsafe.Pointer(x)}
	try("01 has get set clear", func() {
		vp := p.Apply(off("e")).Int32Ptr()
		fmt.Println("01", has(vp), x.e == nil)
		set(vp, 5)
		fmt.Println("01", has(vp), get(vp), *x.e, fmt.Sprintf("%T %v", x.e, *x.e))
		clearp(vp)
		fmt.Println("01", has(vp), x.e == nil)
	})
	try("02 every kind", func() {
		*p.Apply(off("d")).Int64Ptr() = new(int64)
		**p.Apply(off("d")).Int64Ptr() = 1 << 40
		u := uint32(7)
		*p.Apply(off("u")).Uint32Ptr() = &u
		b := true
		*p.Apply(off("fl")).BoolPtr() = &b
		fv := 2.5
		*p.Apply(off("f")).Float64Ptr() = &fv
		s := "name"
		*p.Apply(off("n")).StringPtr() = &s
		t := "plain"
		*p.Apply(off("ps")).StringPtr() = &t
		i := int32(3)
		*p.Apply(off("pi")).Int32Ptr() = &i
		fmt.Println("02", *x.d, *x.u, *x.fl, *x.f, *x.n, *x.ps, *x.pi)
		u, b, fv, s, t, i = 8, false, 3.5, "changed", "too", 4
		fmt.Println("02", *x.d, *x.u, *x.fl, *x.f, *x.n, *x.ps, *x.pi)
		*x.u, *x.fl, *x.f, *x.n = 9, true, 4.5, "back"
		fmt.Println("02", u, b, fv, s, **p.Apply(off("u")).Uint32Ptr(), **p.Apply(off("n")).StringPtr())
		fmt.Println("02", fmt.Sprintf("%T %T %T %T %T", x.d, x.u, x.fl, x.f, x.n))
	})
	try("03 values, not pointers", func() {
		*p.Apply(off("ev")).Int32() = 12
		*p.Apply(off("nv")).String() = "nv"
		*p.Apply(off("fv")).Bool() = true
		x.ev++
		fmt.Println("03", x.ev, x.nv, x.fv, *p.Apply(off("ev")).Int32(), *p.Apply(off("nv")).String(), *p.Apply(off("fv")).Bool())
		ip := p.Apply(off("ev")).Int32()
		*ip += 10
		x.ev *= 2
		fmt.Println("03", x.ev, *ip, *p.Apply(off("state")).Int32())
	})
	try("04 merge and swap", func() {
		y := &msg{}
		q := pointer{unsafe.Pointer(y)}
		set(p.Apply(off("e")).Int32Ptr(), 21)
		merge(q.Apply(off("e")).Int32Ptr(), p.Apply(off("e")).Int32Ptr())
		*y.e++
		fmt.Println("04", *x.e, *y.e, x.e == y.e)
		merge(q.Apply(off("e2")).Int32Ptr(), p.Apply(off("e2")).Int32Ptr())
		fmt.Println("04", y.e2 == nil)
		set(p.Apply(off("e2")).Int32Ptr(), 22)
		a, b := x.e, x.e2
		swap(p.Apply(off("e")).Int32Ptr(), p.Apply(off("e2")).Int32Ptr())
		fmt.Println("04", *x.e, *x.e2, x.e == b, x.e2 == a)
		swap(p.Apply(off("e")).Int32Ptr(), q.Apply(off("e2")).Int32Ptr())
		fmt.Println("04", x.e == nil, *y.e2, y.e2 == b)
		swap(p.Apply(off("e")).Int32Ptr(), p.Apply(off("pi")).Int32Ptr())
		fmt.Println("04", *x.e, x.pi == nil)
	})
	try("05 two pointers to one field", func() {
		x.e = nil
		v1 := p.Apply(off("e")).Int32Ptr()
		v2 := (**int32)(unsafe.Pointer(&x.e))
		v3 := (**int32)(unsafe.Add(unsafe.Pointer(x), unsafe.Offsetof(x.e)))
		*v1 = new(int32)
		**v2 = 31
		fmt.Println("05", **v1, **v3, *x.e, *v1 == *v2, *v2 == *v3, v1 == v2, v2 == v3)
		*v3 = nil
		fmt.Println("05", *v1 == nil, *v2 == nil, x.e == nil)
		n := int32(32)
		*v2 = &n
		n++
		fmt.Println("05", **v1, *x.e, *v3 == &n)
	})
	try("06 kept after the field changes", func() {
		vp := p.Apply(off("e")).Int32Ptr()
		e1, e2 := Enum(41), Enum(42)
		x.e = &e1
		loaded := *vp
		x.e = &e2
		*loaded = 410
		fmt.Println("06", e1, e2, **vp, *loaded, *vp == loaded)
		**vp = 420
		x.e = nil
		fmt.Println("06", e1, e2, *vp == nil, *loaded)
		x.e = &e1
		fmt.Println("06", *vp == loaded, **vp, (*Enum)(unsafe.Pointer(*vp)) == &e1)
	})
	try("07 nested, array, slice element, pointer to a struct", func() {
		np := p.Apply(off("in") + unsafe.Offsetof(x.in.e)).Int32Ptr()
		set(np, 51)
		dp := p.Apply(off("in") + unsafe.Offsetof(x.in.d)).Int64Ptr()
		*dp = new(int64)
		**dp = 52
		for i := range x.arr {
			set(p.Apply(off("arr")+uintptr(i)*unsafe.Sizeof(x.arr[0])).Int32Ptr(), int32(53+i))
		}
		clearp((**int32)(unsafe.Pointer(&x.arr[1])))
		x.sl = make([]*Enum, 3)
		set((**int32)(unsafe.Pointer(&x.sl[2])), 56)
		first := (**int32)(unsafe.Pointer(unsafe.SliceData(x.sl)))
		set(first, 57)
		x.ip = &inner{}
		ipp := pointer{unsafe.Pointer(x.ip)}
		set(ipp.Apply(unsafe.Offsetof(x.ip.e)).Int32Ptr(), 58)
		fmt.Println("07", *x.in.e, *x.in.d, *x.arr[0], x.arr[1] == nil, *x.arr[2], *x.sl[0], x.sl[1] == nil, *x.sl[2], *x.ip.e, x.ip.d == nil)
	})
	try("08 locals and values", func() {
		var e *Enum
		vp := (**int32)(unsafe.Pointer(&e))
		set(vp, 61)
		var m msg
		mp := pointer{unsafe.Pointer(&m)}
		set(mp.Apply(off("e")).Int32Ptr(), 62)
		ms := make([]msg, 3)
		sp := pointer{unsafe.Pointer(&ms[1])}
		set(sp.Apply(off("e2")).Int32Ptr(), 63)
		var am [2]msg
		ap := pointer{unsafe.Pointer(&am)}
		set(ap.Apply(unsafe.Sizeof(am[0])+off("e")).Int32Ptr(), 64)
		c := m
		*c.e = 620
		fmt.Println("08", *e, *m.e, ms[0].e2 == nil, *ms[1].e2, am[0].e == nil, *am[1].e, c.e == m.e)
	})
	try("09 the same pointer type over its own type", func() {
		var pi *int32
		a, b := int32(71), int32(72)
		vp := &pi
		*vp = &a
		wp := &x.pi
		*wp = &b
		swap(vp, wp)
		**vp++
		fmt.Println("09", *pi, *x.pi, a, b, has(vp), get(wp))
		pp := []*int32{&a, nil}
		for i := range pp {
			if !has(&pp[i]) {
				set(&pp[i], 73)
			}
		}
		clearp(vp)
		fmt.Println("09", *pp[0], *pp[1], pi == nil)
	})
	try("10 a loop of sets", func() {
		vp := p.Apply(off("e")).Int32Ptr()
		sum := int32(0)
		for i := int32(0); i < 20000; i++ {
			set(vp, i)
			sum += *(*int32)(unsafe.Pointer(x.e)) % 7
			if i%3 == 0 {
				clearp(vp)
			}
		}
		fmt.Println("10", sum, *x.e)
	})
}
