// An array, its first element and a struct that begins with it are one address in Go, so they are one unsafe.Pointer: equal,
// one map key, and one value to compare-and-swap (issue 71).
package main

import (
	"fmt"
	"sync/atomic"
	"unsafe"
)

type E struct{ a, b int }

type S struct {
	n   int
	arr [4]int
	m   [2][3]int32
	e   [2]E
	in  struct {
		x   byte
		arr [3]uint16
	}
}

type F struct {
	arr [4]int
	n   int
}

type R struct {
	s   string
	arr [4]int
	ps  [2]*int
	ss  [2]string
}

type N struct {
	F
	r R
}

type slot struct{ p unsafe.Pointer }

func P[T any](p *T) unsafe.Pointer { return unsafe.Pointer(p) }

func line(name string, v ...any) { fmt.Println(append([]any{name}, v...)...) }

var g S
var ga [3]int

func variables() {
	var arr [4]int
	h := new([4]int)
	s := make([]int, 5)
	line("var", &arr[0] == (*int)(unsafe.Pointer(&arr)), unsafe.Pointer(&arr) == unsafe.Pointer(&arr[0]), P(&arr) == P(&arr[0]))
	line("heap", &h[0] == (*int)(unsafe.Pointer(h)), unsafe.Pointer(h) == unsafe.Pointer(&h[0]), P(h) == P(&h[0]))
	line("slice", &s[0] == (*int)(unsafe.Pointer((*[5]int)(s))), unsafe.Pointer((*[5]int)(s)) == unsafe.Pointer(&s[0]), unsafe.Pointer((*[2]int)(s[1:])) == unsafe.Pointer(&s[1]))
	line("global", unsafe.Pointer(&ga) == unsafe.Pointer(&ga[0]), &ga[0] == (*int)(unsafe.Pointer(&ga)), unsafe.Pointer(&g.arr) == unsafe.Pointer(&g.arr[0]))

	k := slot{unsafe.Pointer(&arr[0])}
	v := 5
	line("cas", atomic.CompareAndSwapPointer(&k.p, unsafe.Pointer((*int)(unsafe.Pointer(&arr))), unsafe.Pointer(&v)), k.p == unsafe.Pointer(&v))
	k.p = unsafe.Pointer(&arr)
	line("cas2", atomic.CompareAndSwapPointer(&k.p, unsafe.Pointer(&arr[0]), unsafe.Pointer(&v)), k.p == unsafe.Pointer(&v))
}

func fields() {
	var x S
	p := &S{}
	line("field", unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0]), unsafe.Pointer(&p.arr) == unsafe.Pointer(&p.arr[0]), P(&x.arr) == P(&x.arr[0]))
	line("add", unsafe.Add(unsafe.Pointer(&x.arr), 8) == unsafe.Pointer(&x.arr[1]), unsafe.Add(unsafe.Pointer(&x), 8+24) == unsafe.Pointer(&x.arr[3]))
	line("typed", (*[4]int)(x.arr[:]) == &x.arr, (*int)(unsafe.Add(unsafe.Pointer(&x.arr), 8)) == &x.arr[1], (*int)(unsafe.Pointer(&x.arr)) == &x.arr[0])
	line("window", unsafe.Pointer((*[4]int)(x.arr[:])) == unsafe.Pointer(&x.arr), unsafe.Pointer((*[2]int)(x.arr[1:])) == unsafe.Pointer(&x.arr[1]))
	line("inner", unsafe.Pointer(&x.in.arr) == unsafe.Pointer(&x.in.arr[0]), unsafe.Add(unsafe.Pointer(&x.in), 2) == unsafe.Pointer(&x.in.arr[0]))
	line("structs", unsafe.Pointer(&x.e) == unsafe.Pointer(&x.e[0]), unsafe.Pointer(&x.e) == unsafe.Pointer(&x.e[0].a), unsafe.Add(unsafe.Pointer(&x.e), 24) == unsafe.Pointer(&x.e[1].b))
	line("nested", unsafe.Pointer(&x.m) == unsafe.Pointer(&x.m[0]), unsafe.Pointer(&x.m) == unsafe.Pointer(&x.m[0][0]), unsafe.Pointer(&x.m[1]) == unsafe.Pointer(&x.m[1][0]))

	var f F
	line("first", unsafe.Pointer(&f) == unsafe.Pointer(&f.arr), unsafe.Pointer(&f) == unsafe.Pointer(&f.arr[0]), unsafe.Pointer(&f.arr) == unsafe.Pointer(&f.arr[0]))

	var n N
	line("embed", unsafe.Pointer(&n) == unsafe.Pointer(&n.arr[0]), unsafe.Pointer(&n.F) == unsafe.Pointer(&n.arr), unsafe.Pointer(&n.r.arr) == unsafe.Pointer(&n.r.arr[0]))

	r := &R{}
	line("refs", unsafe.Pointer(&r.arr) == unsafe.Pointer(&r.arr[0]), unsafe.Pointer(&r.ps) == unsafe.Pointer(&r.ps[0]), unsafe.Pointer(&r.ss) == unsafe.Pointer(&r.ss[0]), unsafe.Pointer(r) == unsafe.Pointer(&r.s))
}

func elements() {
	xs := make([][3]int, 2)
	ys := [2][3]int{}
	st := make([]S, 2)
	line("elem", unsafe.Pointer(&xs[0]) == unsafe.Pointer(&xs[0][0]), unsafe.Pointer(&xs[1]) == unsafe.Pointer(&xs[1][0]), unsafe.Pointer(&ys[1]) == unsafe.Pointer(&ys[1][0]), unsafe.Pointer(&ys) == unsafe.Pointer(&ys[0][0]))
	line("elemfield", unsafe.Pointer(&st[1].arr) == unsafe.Pointer(&st[1].arr[0]), unsafe.Pointer(&st[1].m[1]) == unsafe.Pointer(&st[1].m[1][0]))
	line("unequal", unsafe.Pointer(&xs[0]) == unsafe.Pointer(&xs[1][0]), unsafe.Pointer(&st[0].arr) == unsafe.Pointer(&st[1].arr[0]), unsafe.Pointer(&st[0].arr) == unsafe.Pointer(&st[0].arr[1]))
}

func keys() {
	var x S
	seen := map[unsafe.Pointer]string{unsafe.Pointer(&x.arr): "arr", unsafe.Pointer(&x.m[1]): "m1"}
	line("map", seen[unsafe.Pointer(&x.arr[0])], seen[unsafe.Pointer(&x.arr[1])] == "", seen[unsafe.Pointer(&x.m[1][0])])

	other := map[unsafe.Pointer]string{unsafe.Pointer(&x.arr[2]): "two"}
	line("map2", other[unsafe.Add(unsafe.Pointer(&x.arr), 16)], other[unsafe.Pointer(&x.arr)] == "")

	var a, b any = unsafe.Pointer(&x.arr), unsafe.Pointer(&x.arr[0])
	line("any", a == b)

	x.arr = [4]int{1, 2, 3, 4}
	line("after store", unsafe.Pointer(&x.arr) == unsafe.Pointer(&x.arr[0]), seen[unsafe.Pointer(&x.arr[0])])

	y := x
	line("copy", unsafe.Pointer(&y.arr) == unsafe.Pointer(&x.arr[0]), unsafe.Pointer(&y.arr) == unsafe.Pointer(&y.arr[0]))

	sl := x.arr[:]
	line("kept", unsafe.Pointer(&sl[0]) == unsafe.Pointer(&x.arr), unsafe.Pointer(unsafe.SliceData(sl)) == unsafe.Pointer(&x.arr), uintptr(unsafe.Pointer(&x.arr[3]))-uintptr(unsafe.Pointer(&x.arr)))
}

func main() {
	variables()
	fields()
	elements()
	keys()
	stores()
}
