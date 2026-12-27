package main

import (
	"fmt"
	"runtime"
	"time"
	"weak"
)

type inner struct {
	tag [16]byte
	n   int
}
type buf struct {
	data [64]byte
	name string
	in   inner
	rows [3]inner
	grid [2][8]int32
	inner
	ptrs [4]*int
	none [0]int
}
type named [32]byte
type holder struct{ h named }
type gen[T any] struct {
	v [8]T
	s string
}

// interior leaves the finalizer out: Go takes one for the start of an allocation only.
var interior bool

//go:noinline
func collect(done func() bool, n int) {
	for i := 0; i < n && !done(); i++ {
		runtime.GC()
		time.Sleep(3 * time.Millisecond)
	}
}

// keep makes an object, registers all three observers, and returns what part gives.
func keep[T any](what string, mk func() *T, part func(*T) any) {
	var fin, cl bool
	finc, clc := make(chan bool, 1), make(chan bool, 1)
	var w weak.Pointer[T]
	var held any
	func() {
		a, b, c := mk(), mk(), mk()
		if interior {
			finc <- true
		} else {
			runtime.SetFinalizer(a, func(*T) { finc <- true })
		}
		runtime.AddCleanup(b, func(int) { clc <- true }, 1)
		w = weak.Make(c)
		held = []any{part(a), part(b), part(c)}
	}()
	poll := func() bool {
		select {
		case <-finc:
			fin = true
		default:
		}
		select {
		case <-clc:
			cl = true
		default:
		}
		return fin && cl && w.Value() == nil
	}
	collect(poll, 6)
	fmt.Printf("%-28s held: finalizer %v, cleanup %v, weak nil %v", what, fin, cl, w.Value() == nil)
	runtime.KeepAlive(held)
	held = nil
	collect(poll, 200)
	fmt.Printf("; let go: %v %v %v\n", fin, cl, w.Value() == nil)
}

func mkBuf() *buf { return &buf{name: "x"} }

func main() {
	keep("nothing", mkBuf, func(b *buf) any { return nil })
	keep("slice", mkBuf, func(b *buf) any { return b.data[:6] })
	keep("slice of a slice", mkBuf, func(b *buf) any { return b.data[:][10:20] })
	keep("element", mkBuf, func(b *buf) any { return &b.data[3] })
	keep("array pointer", mkBuf, func(b *buf) any { return &b.data })
	keep("name", mkBuf, func(b *buf) any { return &b.name })
	keep("nested struct", mkBuf, func(b *buf) any { return &b.in })
	keep("nested struct's slice", mkBuf, func(b *buf) any { return b.in.tag[:] })
	keep("array of structs", mkBuf, func(b *buf) any { return b.rows[:] })
	keep("its element", mkBuf, func(b *buf) any { return &b.rows[1] })
	keep("its element's slice", mkBuf, func(b *buf) any { return b.rows[1].tag[:] })
	keep("its element's field", mkBuf, func(b *buf) any { return &b.rows[2].n })
	keep("row of a grid", mkBuf, func(b *buf) any { return b.grid[1][:] })
	keep("grid", mkBuf, func(b *buf) any { return b.grid[:] })
	keep("embedded", mkBuf, func(b *buf) any { return &b.inner })
	keep("embedded's field", mkBuf, func(b *buf) any { return &b.n })
	keep("embedded's slice", mkBuf, func(b *buf) any { return b.tag[:] })
	keep("array of pointers", mkBuf, func(b *buf) any { return b.ptrs[:2] })
	keep("closure over slice", mkBuf, func(b *buf) any { s := b.data[:]; return func() byte { return s[0] } })
	keep("after whole assignment", mkBuf, func(b *buf) any { *b = buf{name: "y"}; return b.data[:] })
	keep("after array assignment", mkBuf, func(b *buf) any { b.data = [64]byte{1}; return b.data[:] })
	keep("slice, then assignment", mkBuf, func(b *buf) any { s := b.data[:]; *b = buf{}; return s })
	keep("range copy", mkBuf, func(b *buf) any { a := b.data; return a[:] })
	keep("named array", func() *holder { return &holder{} }, func(h *holder) any { return h.h[:] })
	keep("generic", func() *gen[string] { return &gen[string]{} }, func(g *gen[string]) any { return g.v[2:4] })
	keep("new array", func() *[32]byte { return new([32]byte) }, func(a *[32]byte) any { return a[:3] })
	keep("new array, element", func() *[32]int { return new([32]int) }, func(a *[32]int) any { return &a[3] })
	keep("array of arrays", func() *[4][8]int { return new([4][8]int) }, func(a *[4][8]int) any { return a[3][:] })
	interior = true
	keep("slice element", func() *inner { return &make([]inner, 4)[1] }, func(a *inner) any { return a.tag[:] })
	keep("other slice element", func() *inner { return &make([]inner, 4)[1] }, func(a *inner) any { return &a.n })
	keep("array field pointer", func() *[64]byte { return &mkBuf().data }, func(a *[64]byte) any { return a[:3] })
	keep("inner's field", func() *int { return &mkBuf().in.n }, func(a *int) any { return a })
}
