// FieldNumberPlaces: the number of a number field beside a reference, uintptr(unsafe.Pointer(&t.n)), is at the distance from
// the numbers of t and of its other fields that Go puts it at, and stays what it was when the collector moves t (issue #72).
// The number still names the field: a pointer made from it, or from it and an offset, reads and writes t.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type in struct {
	x uint16
	y uint32
}

type T struct {
	a int32
	b int64
	p *int
	in
	s   string
	c   uint32
	arr [4]int16
	f   func()
}

func num[E any](p *E) uintptr { return uintptr(unsafe.Pointer(p)) }

func check(title string, t *T) {
	base := uintptr(unsafe.Pointer(t))
	fmt.Println(title, "distance", uintptr(unsafe.Pointer(&t.a))-base, uintptr(unsafe.Pointer(&t.b))-base, uintptr(unsafe.Pointer(&t.p))-base,
		uintptr(unsafe.Pointer(&t.in))-base, uintptr(unsafe.Pointer(&t.in.y))-base, uintptr(unsafe.Pointer(&t.s))-base, uintptr(unsafe.Pointer(&t.c))-base, uintptr(unsafe.Pointer(&t.f))-base)
	fmt.Println(title, "generic", num(&t.a)-num(t), num(&t.b)-num(&t.a), num(&t.c)-num(&t.y))
	fmt.Println(title, "first", uintptr(unsafe.Pointer(&t.a)) == base, num(&t.x) == num(&t.in))
	m := map[uintptr]string{
		uintptr(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.b))): "b",
		base + unsafe.Offsetof(t.c):                                  "c",
		uintptr(unsafe.Pointer(&t.y)):                                "y",
	}
	fmt.Println(title, "map", m[uintptr(unsafe.Pointer(&t.b))], m[uintptr(unsafe.Pointer(&t.c))], m[base+unsafe.Offsetof(t.in)+unsafe.Offsetof(t.in.y)])
	runtime.GC()
	fmt.Println(title, "after GC", m[uintptr(unsafe.Pointer(&t.b))], m[uintptr(unsafe.Pointer(&t.c))], uintptr(unsafe.Pointer(&t.b))-uintptr(unsafe.Pointer(t)))

	*(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.b)))) = 11
	*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.b)) + unsafe.Offsetof(t.c) - unsafe.Offsetof(t.b))) = 12
	*(*int32)(unsafe.Add(unsafe.Pointer(&t.b), -8)) = 13
	atomic.AddUint32((*uint32)(unsafe.Pointer(&t.y)), 14)
	fmt.Println(title, "stores", t.a, t.b, t.y, t.c)

	bytes := unsafe.Slice((*byte)(unsafe.Pointer(&t.b)), 8)
	bytes[1] = 1
	(*[8]byte)(unsafe.Pointer(&t.b))[2] = 1
	*(*byte)(unsafe.Add(unsafe.Pointer(&t.b), 3)) = 1
	*(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&t.b)) + 4)) = 1
	*(*[2]uint16)(unsafe.Pointer(&t.c)) = [2]uint16{1, 2}
	fmt.Println(title, "bytes", t.b, t.c, bytes)

	v := reflect.ValueOf(t).Elem()
	fmt.Println(title, "reflect", v.Field(1).UnsafeAddr()-v.UnsafeAddr(), v.Field(1).Addr().Pointer() == uintptr(unsafe.Pointer(&t.b)), v.Field(1).UnsafeAddr() == uintptr(unsafe.Pointer(&t.b)),
		fmt.Sprintf("%p", &t.b) == fmt.Sprintf("0x%x", uintptr(unsafe.Pointer(&t.b))))
	q := unsafe.Pointer(&t.c)
	fmt.Println(title, "pointers", unsafe.Add(q, -int(unsafe.Offsetof(t.c))) == unsafe.Pointer(t), unsafe.Add(unsafe.Pointer(&t.a), 8) == unsafe.Pointer(&t.b), unsafe.Pointer(uintptr(q)) == q, (*uint32)(unsafe.Pointer(uintptr(q))) == &t.c)
}

// hide loses the pointer in a number, as a helper that hides it from Go's escape analysis does. Called through a variable, the
// result carries nothing but the number.
func hide(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

var through = hide

// hidden reads and writes, by such a number, a variable that holds a pointer, a pointer field beside a number field, and that field.
func hidden() {
	v, w := 7, 8
	x := unsafe.Pointer(&v)
	fmt.Print("hidden ", *(*int)(*(*unsafe.Pointer)(through(unsafe.Pointer(&x)))))
	*(*unsafe.Pointer)(through(unsafe.Pointer(&x))) = unsafe.Pointer(&w)
	y := &v
	*(*unsafe.Pointer)(through(unsafe.Pointer(&y))) = x
	fmt.Println("", *(*int)(x), *y)

	t := &T{b: -1, p: &v, s: "beside"}
	at := uintptr(unsafe.Pointer(&t.b))
	fmt.Print("beside ", *(*int)(*(*unsafe.Pointer)(unsafe.Pointer(at + unsafe.Offsetof(t.p) - unsafe.Offsetof(t.b)))))
	*(*unsafe.Pointer)(unsafe.Pointer(at + unsafe.Offsetof(t.p) - unsafe.Offsetof(t.b))) = unsafe.Pointer(&w)
	fmt.Println("", *t.p, *(*string)(unsafe.Pointer(at - unsafe.Offsetof(t.b) + unsafe.Offsetof(t.s))))

	u := reflect.NewAt(reflect.TypeOf(uint64(0)), through(unsafe.Pointer(&t.b))).Elem()
	fmt.Print("NewAt ", u.Uint())
	u.SetUint(5)
	fmt.Println("", t.b, reflect.NewAt(reflect.TypeOf(T{}), through(unsafe.Pointer(&t.a))).Elem().Field(1).Int())
}

func main() {
	check("new", &T{s: "s"})
	var t T
	check("var", &t)
	ts := make([]T, 3)
	check("element", &ts[1])
	fmt.Println(ts[0].b, ts[2].b, uintptr(unsafe.Pointer(&ts[2].b))-uintptr(unsafe.Pointer(&ts[1].b)), uintptr(unsafe.Pointer(&ts[2].c))-uintptr(unsafe.Pointer(&ts[0])))
	var a [3]*int
	fmt.Println("pointers", uintptr(unsafe.Pointer(&a[2]))-uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&a[0])) == uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&a[2]))-uintptr(unsafe.Pointer(&a[1])))
	hidden()
	rowTables()
	nestedTables()
	definedArrays()
	flatWalks()
}
