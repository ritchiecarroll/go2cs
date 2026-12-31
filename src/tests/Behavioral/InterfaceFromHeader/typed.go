package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type rtype struct {
	size uintptr
	rest [5]uintptr
}

type emptyInterface struct {
	typ *rtype
	ptr unsafe.Pointer
}

type opaque struct {
	_type *struct{}
	data  unsafe.Pointer
}

type words struct{ typ, ptr unsafe.Pointer }

type rec struct {
	A int
	B string
}

func (r *rec) String() string { return r.B }

type named string

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("panic", r)
		}
	}()
	fmt.Print(name, " ")
	f()
}

func typeOf(v any) *rtype { return (*emptyInterface)(unsafe.Pointer(&v)).typ }

func ptrOf(v any) unsafe.Pointer { return (*emptyInterface)(unsafe.Pointer(&v)).ptr }

func make1(t *rtype, p unsafe.Pointer) any {
	return *(*any)(unsafe.Pointer(&emptyInterface{typ: t, ptr: p}))
}

type decoder struct {
	typ *rtype
	f   func(p unsafe.Pointer)
}

func (d *decoder) face(p unsafe.Pointer) (v any) {
	e := (*emptyInterface)(unsafe.Pointer(&v))
	e.typ = d.typ
	e.ptr = p
	return
}

func typed() {
	r := &rec{1, "one"}
	t := typeOf(r)
	try("same", func() {
		fmt.Println(t == typeOf(&rec{}), t == typeOf(rec{}), t != nil, typeOf(nil) == nil, typeOf(1) == typeOf(2), typeOf(1) == typeOf("a"))
	})
	try("key", func() {
		m := map[*rtype]string{typeOf(1): "int", typeOf(r): "rec", typeOf(named("")): "named"}
		fmt.Println(m[typeOf(5)], m[typeOf(&rec{})], m[typeOf(named("x"))], m[typeOf("")] == "", len(m))
	})
	try("number", func() {
		fmt.Println(uintptr(unsafe.Pointer(t)) == uintptr(unsafe.Pointer(typeOf(r))), uintptr(unsafe.Pointer(t)) == uintptr(unsafe.Pointer(typeOf(1))))
	})
	try("pointer", func() { v := make1(t, unsafe.Pointer(r)); fmt.Println(v.(*rec) == r, v) })
	n := 7
	try("int", func() { fmt.Println(make1(typeOf(0), unsafe.Pointer(&n)).(int)) })
	try("named", func() { s := "nn"; fmt.Printf("%T\n", make1(typeOf(named("")), unsafe.Pointer(&s))) })
	s := []string{"a"}
	try("slice", func() { fmt.Println(make1(typeOf(s), unsafe.Pointer(&s)).([]string)) })
	x := rec{2, "two"}
	try("struct", func() { fmt.Println(make1(typeOf(x), ptrOf(x)).(rec)) })
	m := map[string]int{"a": 1}
	try("map", func() { fmt.Println(make1(typeOf(m), *(*unsafe.Pointer)(unsafe.Pointer(&m))).(map[string]int)) })
	try("mapptr", func() { fmt.Println(make1(typeOf(m), ptrOf(m)).(map[string]int)) })
	try("nil", func() { fmt.Println(make1(nil, nil) == nil) })
	try("fields", func() { d := &decoder{typ: t}; fmt.Println(d.face(unsafe.Pointer(r)).(*rec) == r) })
	try("opaque", func() {
		var v any = r
		o := *(*opaque)(unsafe.Pointer(&v))
		w := *(*any)(unsafe.Pointer(&o))
		fmt.Println(w == v, o._type != nil)
	})
	try("reflect", func() {
		rt := reflect.TypeOf(r)
		tt := (*rtype)((*words)(unsafe.Pointer(&rt)).ptr)
		fmt.Println(tt == t, make1(tt, unsafe.Pointer(r)).(*rec) == r)
	})
	try("new", func() {
		rt := reflect.TypeOf(x)
		p := reflect.New(rt)
		v := make1(typeOf(p.Interface()), p.UnsafePointer())
		v.(*rec).A = 9
		fmt.Println(p.Elem().Field(0).Int())
	})
	try("store", func() {
		var h emptyInterface
		*(*any)(unsafe.Pointer(&h)) = r
		fmt.Println(h.typ == t, (*rec)(h.ptr) == r)
		*(*any)(unsafe.Pointer(&h)) = nil
		fmt.Println(h.typ == nil, h.ptr == nil)
	})
	try("storewords", func() {
		var h words
		*(*any)(unsafe.Pointer(&h)) = 12
		fmt.Println(*(*int)(h.ptr), *(*any)(unsafe.Pointer(&h)))
	})
	try("follow", func() {
		h := emptyInterface{t, unsafe.Pointer(r)}
		p := (*any)(unsafe.Pointer(&h))
		fmt.Println((*p).(*rec).A)
		h.ptr = unsafe.Pointer(&rec{5, "five"})
		fmt.Println((*p).(*rec).A)
		h.typ, h.ptr = typeOf(n), unsafe.Pointer(&n)
		fmt.Println(*p)
	})
	try("carried", func() {
		h := emptyInterface{t, unsafe.Pointer(r)}
		u := unsafe.Pointer(&h)
		fmt.Println((*(*any)(u)).(*rec) == r)
	})
	try("carriedwords", func() {
		h := words{unsafe.Pointer(t), unsafe.Pointer(r)}
		fmt.Println(readAny(unsafe.Pointer(&h)).(*rec) == r)
	})
	try("notpointer", func() {
		var e error = fmt.Errorf("bad")
		var v any = e
		fmt.Println(make1(typeOf(v), ptrOf(v)))
	})
	try("size", func() { fmt.Println(typeOf(x).size, typeOf(n).size) })
}

func readAny(p unsafe.Pointer) any { return *(*any)(p) }

func stores() {
	try("stores", func() {
		var h, g emptyInterface
		*(*any)(unsafe.Pointer(&h)), *(*any)(unsafe.Pointer(&g)) = 1, "two"
		fmt.Println(*(*any)(unsafe.Pointer(&h)), *(*any)(unsafe.Pointer(&g)))
		*(*any)(unsafe.Pointer(&h)) = rec{6, "six"}
		fmt.Println(*(*any)(unsafe.Pointer(&h)), h.typ == typeOf(rec{}))
		*(*any)(unsafe.Pointer(&h)) = named("n")
		fmt.Println(h.typ == typeOf(named("")))
		var e error = fmt.Errorf("e")
		*(*any)(unsafe.Pointer(&h)) = e
		fmt.Println(*(*any)(unsafe.Pointer(&h)))
		*(*any)(unsafe.Pointer(&h)), _ = two()
		fmt.Println(*(*any)(unsafe.Pointer(&h)))
		k := []emptyInterface{{}, {}}
		*(*any)(unsafe.Pointer(&k[1])) = int8(3)
		fmt.Printf("%T\n", *(*any)(unsafe.Pointer(&k[1])))
		var o struct{ e emptyInterface }
		*(*any)(unsafe.Pointer(&o.e)) = uint8(3)
		fmt.Printf("%T\n", *(*any)(unsafe.Pointer(&o.e)))
	})
}

func two() (any, error) { return 3.5, nil }
