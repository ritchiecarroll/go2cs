package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type In struct{ x, y int }
type Deep struct {
	k  int
	in In
	z  [3]int
}
type S struct {
	a, b int
	in   In
	arr  [4]int
	d    Deep
	ins  [3]In
}
type R struct {
	p  *int
	in In
	s  string
	ar [3]int
}
type A2 [2]int
type way struct {
	name string
	k    any
}

func pair(place string, ws ...way) {
	for i := range ws {
		for j := i + 1; j < len(ws); j++ {
			a, b := ws[i], ws[j]
			m := map[any]int{a.k: 1}
			_, in := m[b.k]
			m2 := map[any]int{b.k: 1}
			_, back := m2[a.k]
			var s sync.Map
			s.Store(a.k, 1)
			_, sm := s.Load(b.k)
			fmt.Println(place+"|"+a.name+"|"+b.name+": eq", a.k == b.k, b.k == a.k, "map", in, back, "sync", sm)
		}
	}
}

func at[T any](p unsafe.Pointer, off int) *T { return (*T)(unsafe.Add(p, off)) }

func main() {
	s := &S{}
	in := &s.in
	pair("s.in.y", way{"&s.in.y", &s.in.y}, way{"p.y", &in.y}, way{"add from s", at[int](unsafe.Pointer(s), 24)}, way{"add from &s.in", at[int](unsafe.Pointer(in), 8)}, way{"add from &s.in.x", at[int](unsafe.Pointer(&s.in.x), 8)}, way{"add from &s.b", at[int](unsafe.Pointer(&s.b), 16)}, way{"back from s.in.y", at[int](unsafe.Pointer(&s.in.y), 0)})
	d := &s.d
	di := &d.in
	pair("s.d.in.y", way{"path", &s.d.in.y}, way{"d", &d.in.y}, way{"di", &di.y}, way{"add d", at[int](unsafe.Pointer(d), 16)}, way{"add di", at[int](unsafe.Pointer(di), 8)}, way{"add s", at[int](unsafe.Pointer(s), 80)})
	pair("s.arr[1]", way{"path", &s.arr[1]}, way{"slice", &s.arr[:][1]}, way{"add &s.arr", at[int](unsafe.Pointer(&s.arr), 8)}, way{"add &s.arr[0]", at[int](unsafe.Pointer(&s.arr[0]), 8)}, way{"add &arr[3]", at[int](unsafe.Pointer(&s.arr[3]), -16)})
	i1 := &s.ins[1]
	pair("s.ins[1].y", way{"path", &s.ins[1].y}, way{"i1", &i1.y}, way{"add i1", at[int](unsafe.Pointer(i1), 8)}, way{"add ins", at[int](unsafe.Pointer(&s.ins), 24)})
	sl := []S{{}, {}}
	e := &sl[1]
	ei := &e.in
	pair("sl[1].in.y", way{"path", &sl[1].in.y}, way{"e", &e.in.y}, way{"ei", &ei.y}, way{"add e", at[int](unsafe.Pointer(e), 24)}, way{"add ei", at[int](unsafe.Pointer(ei), 8)}, way{"add &sl[1].in.x", at[int](unsafe.Pointer(&sl[1].in.x), 8)})
	pair("sl[1].in", way{"path", &sl[1].in}, way{"add e", at[In](unsafe.Pointer(e), 16)}, way{"add e.b", at[In](unsafe.Pointer(&e.b), 8)})
	r := &R{}
	ri := &r.in
	pair("r.in.y", way{"path", &r.in.y}, way{"ri", &ri.y}, way{"cast", (*int)(unsafe.Pointer(&r.in.y))})
	pair("r.ar[1]", way{"path", &r.ar[1]}, way{"slice", &r.ar[:][1]}, way{"add", at[int](unsafe.Pointer(&r.ar[0]), 8)}, way{"add arr", at[int](unsafe.Pointer(&r.ar), 8)})
	g := [2][3]int{}
	row := &g[1]
	pair("g[1][2]", way{"path", &g[1][2]}, way{"row", &row[2]}, way{"slice", &g[1][:][2]}, way{"add row", at[int](unsafe.Pointer(row), 16)})
	k := uint64(1)
	pair("k high half", way{"add", at[uint32](unsafe.Pointer(&k), 4)}, way{"slice", &unsafe.Slice((*uint32)(unsafe.Pointer(&k)), 2)[1]}, way{"struct", &(*struct{ lo, hi uint32 })(unsafe.Pointer(&k)).hi})
	ints := []int{1, 2, 3, 4, 5, 6}
	pair("DIFFERENT TYPES", way{"*[2]int", (*[2]int)(ints)}, way{"*[3]int", (*[3]int)(ints)}, way{"*A2", (*A2)(ints)}, way{"*int", &ints[0]}, way{"unsafe", unsafe.Pointer(&ints[0])}, way{"[]int ptr", &ints}, way{"*[0]int", (*[0]int)(ints)})
	pair("DIFFERENT PLACES", way{"[0:2]", (*[2]int)(ints[0:])}, way{"[1:3]", (*[2]int)(ints[1:])}, way{"&s", s}, way{"&s.a", &s.a}, way{"&s.b", &s.b}, way{"&s.in", &s.in}, way{"&s.in.x", &s.in.x}, way{"sl0", &sl[0]}, way{"sl1", &sl[1]})
	a := [4]int{}
	pair("LENGTHS THROUGH unsafe", way{"&a", &a}, way{"*[2]int cast", (*[2]int)(unsafe.Pointer(&a))}, way{"*[2]int slice", (*[2]int)(a[:])}, way{"*[4]int cast", (*[4]int)(unsafe.Pointer(&a[0]))}, way{"*[3]int add", at[[3]int](unsafe.Pointer(&a[0]), 0)})
	pair("SAME LENGTH", way{"cast", (*[2]int)(unsafe.Pointer(&a))}, way{"slice", (*[2]int)(a[:])}, way{"add", at[[2]int](unsafe.Pointer(&a[1]), -8)})
}
