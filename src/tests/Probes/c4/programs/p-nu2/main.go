package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

type X struct {
	arr [4]int
	n   int
}
type T1 struct {
	tag byte
	arr [4]int
	n   int
}
type Hdr struct {
	tag byte
	pad [3]byte
	n   int32
}
type P3 struct {
	a int32
	b int64
	p *int
}
type FPair struct{ X, Y int }
type arr3 [3]int
type LA struct{ A, B uint32 }
type tokens struct {
	Count uint32
	Arr   [1]LA
}

func (t *tokens) all() []LA { return unsafe.Slice(&t.Arr[0], int(t.Count)) }

func gen[T any](p unsafe.Pointer) any { return (*T)(p) }

func main() {
	s := [3]string{"a", "b", "c"}
	g := [2][4]int{}
	try("eq str", func() any { return any((*[2]string)(unsafe.Pointer(&s))) == any(&s) })
	try("len str", func() any { p := (*[2]string)(unsafe.Pointer(&s)); return len(p[:]) })
	try("eq arr", func() any { return any((*[1][4]int)(unsafe.Pointer(&g))) == any(&g) })
	try("eq inner", func() any { return any((*[2][2]int)(unsafe.Pointer(&g))) == any(&g) })
	n4 := make([]int, 4)
	try("past end", func() any { return any((*[1 << 10]int)(unsafe.Pointer(&n4[0]))) == any((*[4]int)(n4)) })
	a4 := [4]int{1, 2, 3, 4}
	try("generic", func() any { return gen[[2]int](unsafe.Pointer(&a4)) == any(&a4) })
	try("num", func() any { return any((*[2]int)(unsafe.Pointer(&a4))) == any(&a4) })
	try("num store", func() any { q := a4; p := (*[2]int)(unsafe.Pointer(&q)); *p = [2]int{8, 9}; return q })
	try("wk short", func() any { return any((*[2]string)(s[:2])) == any(&s) })

	x := &X{}
	xs := make([][3]int, 2)
	try("field first", func() any { return unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0]) })
	try("field 1", func() any { return unsafe.Add(unsafe.Pointer(&x.arr), 8) == unsafe.Pointer(&x.arr[1]) })
	try("elem", func() any { return unsafe.Pointer(&xs[0]) == unsafe.Pointer(&xs[0][0]) })
	try("struct", func() any { return unsafe.Pointer(x) == unsafe.Pointer(&x.arr[0]) })
	try("slice conv", func() any { return unsafe.Pointer((*[4]int)(x.arr[:])) == unsafe.Pointer(&x.arr) })
	try("typed", func() any { return (*[4]int)(x.arr[:]) == &x.arr })
	try("arr var", func() any { return unsafe.Pointer(&a4) == unsafe.Pointer(&a4[0]) })
	try("first conv", func() any { return &a4[0] == (*int)(unsafe.Pointer(&a4)) })

	t := &T1{n: 7}
	try("beside", func() any { return *(*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8)) })
	try("down", func() any { return *(*int)(unsafe.Add(unsafe.Pointer(&t.n), -8)) })
	var m [3][4]int
	m[1][1] = 5
	try("matrix", func() any { return *(*int)(unsafe.Add(unsafe.Pointer(&m[0][0]), 5*8)) })
	try("offsetof", func() any { return *(*int)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.n))) })
	hd := &Hdr{tag: 1, n: 9}
	try("round eq", func() any { return (*Hdr)(unsafe.Pointer(uintptr(unsafe.Pointer(&hd.pad[2])) &^ 3)) == hd })
	try("round tag", func() any { return (*Hdr)(unsafe.Pointer(uintptr(unsafe.Pointer(&hd.pad[2])) &^ 3)).tag })
	try("round n", func() any { return (*Hdr)(unsafe.Pointer(uintptr(unsafe.Pointer(&hd.pad[2])) &^ 3)).n })

	q := new(P3)
	try("dist", func() any { return uintptr(unsafe.Pointer(&q.b))-uintptr(unsafe.Pointer(q)) == 8 })
	try("first num", func() any { return uintptr(unsafe.Pointer(&q.a)) == uintptr(unsafe.Pointer(q)) })
	try("map num", func() any {
		m := map[uintptr]string{uintptr(unsafe.Add(unsafe.Pointer(q), unsafe.Offsetof(q.b))): "b"}
		return m[uintptr(unsafe.Pointer(&q.b))]
	})
	try("ptr eq", func() any { return unsafe.Pointer(&q.a) == unsafe.Pointer(q) })

	data := []byte{1, 0, 2, 0, 3, 0, 4, 0}
	try("big kept", func() any { p := (*[1 << 29]uint16)(unsafe.Pointer(&data[0])); return p[:4] })
	try("big index", func() any { p := (*[1 << 29]uint16)(unsafe.Pointer(&data[0])); return p[1] })
	try("big at once", func() any { return (*[1 << 29]uint16)(unsafe.Pointer(&data[0]))[:4:4] })

	buf := []byte{1, 0, 0, 0, 5, 0, 0, 0, 6, 0, 0, 0}
	try("tokens", func() any { return (*tokens)(unsafe.Pointer(&buf[0])).Count })
	try("tokens all", func() any { return (*tokens)(unsafe.Pointer(&buf[0])).all() })
	try("tokens wk", func() any { return unsafe.Slice((*LA)(unsafe.Pointer(&buf[4])), 1) })

	fv := 1.5
	try("newat bits", func() any { return *(reflect.NewAt(reflect.TypeOf(uint64(0)), unsafe.Pointer(&fv)).Interface().(*uint64)) })
	try("newat num", func() any { u := uintptr(unsafe.Pointer(&fv)); return *(reflect.NewAt(reflect.TypeOf(uint64(0)), unsafe.Pointer(u)).Interface().(*uint64)) })
	try("newat bytes", func() any { return *(reflect.NewAt(reflect.TypeOf(uint32(0)), unsafe.Pointer(&data[1])).Interface().(*uint32)) })
	var up unsafe.Pointer
	z := 3
	try("slot", func() any { *(**int)(unsafe.Pointer(&up)) = &z; return *(*int)(up) })
	pa := &[3]int{2, 3, 4}
	try("arr slot", func() any { return (*(**arr3)(unsafe.Pointer(&pa)))[0] })
	try("arr wk", func() any { return (*arr3)(pa)[0] })
	try("num ptr", func() any { sl := make([]int64, 4); n := uintptr(unsafe.Pointer(&sl[0])) + 16; return (*int64)(unsafe.Pointer(n)) == &sl[2] })
}
