package main

import (
	"fmt"
	"runtime"
	"unsafe"
	"weak"
)

type rec struct {
	a    int64
	name string
	b    int32
}
type own struct {
	x int32
	m rec
	s [2]string
}
type eface struct {
	_    uintptr
	data unsafe.Pointer
}

func word(i any) *byte { return (*byte)((*eface)(unsafe.Pointer(&i)).data) }
func try(n string, f func() bool) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

// A value and its first field or element are one place, also where a struct holds strings.
func equalPointers() {
	o := &own{}
	try("direct x", func() bool { return (*byte)(unsafe.Pointer(&o.x)) == (*byte)(unsafe.Pointer(o)) })
	try("direct m", func() bool { return (*byte)(unsafe.Pointer(&o.m)) == (*byte)(unsafe.Pointer(&o.m)) })
	try("direct m.a", func() bool { return (*byte)(unsafe.Pointer(&o.m.a)) == (*byte)(unsafe.Pointer(&o.m)) })
	try("direct m.name", func() bool { return (*byte)(unsafe.Pointer(&o.m.name)) == (*byte)(unsafe.Pointer(&o.m.name)) })
	try("direct m.b", func() bool { return (*byte)(unsafe.Pointer(&o.m.b)) == (*byte)(unsafe.Pointer(&o.m.b)) })
	try("direct s", func() bool { return (*byte)(unsafe.Pointer(&o.s)) == (*byte)(unsafe.Pointer(&o.s[0])) })
	try("direct s1", func() bool { return (*byte)(unsafe.Pointer(&o.s[1])) == (*byte)(unsafe.Pointer(&o.s[1])) })
	try("word o", func() bool { return word(o) == word(o) })
	try("word x", func() bool { return word(&o.x) == word(o) })
	try("word m", func() bool { return word(&o.m) == word(&o.m) })
	try("word m.a", func() bool { return word(&o.m.a) == word(&o.m) })
	try("word m.name", func() bool { return word(&o.m.name) == word(&o.m.name) })
	try("word s", func() bool { return word(&o.s) == word(&o.s[0]) })
	try("word s1", func() bool { return word(&o.s[1]) == word(&o.s[1]) })
}

type row [3]int64
type grid struct {
	name string
	rows [2]row
	b    [4]byte
}

func gc() {
	for i := 0; i < 4; i++ {
		runtime.GC()
	}
}

func fill() [4]int64 { return [4]int64{9, 8, 7, 6} }

var pkg [4]int64

// An assignment to an array writes its elements, and the array stays where it is.
func assignedArrays() {
	var a [4]int64
	p := &a
	w := weak.Make(p)
	we := weak.Make(&a[1])
	a = [4]int64{1, 2, 3, 4}
	gc()
	fmt.Println("variable", w == weak.Make(p), w == weak.Make(&a), w.Value() == p, we == weak.Make(&a[1]), we == weak.Make(&p[1]), we.Value() != nil && *we.Value() == 2)
	b := fill()
	a = b
	gc()
	fmt.Println("copied", w == weak.Make(p), w.Value() == p, we == weak.Make(&a[1]), we.Value() != nil && *we.Value() == 8)
	*p = fill()
	a, b = b, a
	gc()
	fmt.Println("swapped", w == weak.Make(p), w.Value() == p, we == weak.Make(&a[1]))
	for i, x := range []([4]int64){{1}, {2}} {
		a = x
		gc()
		fmt.Println("range", i, w == weak.Make(p), w.Value() == p, we == weak.Make(&a[1]))
	}
	g := &grid{name: "g"}
	wr := weak.Make(&g.rows[1])
	wa := weak.Make(&g.rows)
	wb := weak.Make(&g.b)
	g.rows[1] = row{1, 2, 3}
	g.b = [4]byte{1, 2}
	gc()
	fmt.Println("fields", wr == weak.Make(&g.rows[1]), wa == weak.Make(&g.rows), wb == weak.Make(&g.b), wr.Value() == &g.rows[1], wa.Value() == &g.rows, wb.Value() == &g.b)
	*g = grid{name: "h"}
	gc()
	fmt.Println("whole", wr == weak.Make(&g.rows[1]), wa == weak.Make(&g.rows), wb == weak.Make(&g.b), wr.Value() == &g.rows[1], wa.Value() == &g.rows, wb.Value() == &g.b)
	n := new([4]int64)
	x := weak.Make((*byte)(unsafe.Pointer(n)))
	*n = fill()
	gc()
	fmt.Println("new", x == weak.Make((*byte)(unsafe.Pointer(n))), x.Value() == (*byte)(unsafe.Pointer(&n[0])))
	pw := weak.Make(&pkg)
	pkg = fill()
	gc()
	fmt.Println("package", pw == weak.Make(&pkg), pw.Value() == &pkg)
	s := a[:2]
	sw := weak.Make((*[2]int64)(s))
	a = fill()
	gc()
	fmt.Println("slice", sw == weak.Make((*[2]int64)(a[:])), sw.Value() == (*[2]int64)(s), s[0])
	runtime.KeepAlive(g)
	runtime.KeepAlive(n)
}
