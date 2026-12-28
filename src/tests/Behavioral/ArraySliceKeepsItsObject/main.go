// A slice of an array field, or a pointer to one of its elements, keeps the whole object in Go: its finalizer and its cleanups wait
// for it, and a weak pointer still gives it. An array has storage of its own in C#, so the object's end was told too early.
package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
	"weak"
)

type in struct{ words [16]int64 }
type key [40]byte
type deep struct {
	id   int
	data [64]byte
	in
	list [4]in
	grid [3][32]byte
	def  key
}

type hollow struct {
	_    [0]func()
	n    int
	z    [0]int
	rows [2][0]byte
	data [32]byte
}

func newDeep() *deep {
	d := &deep{id: 1}
	d.data[1], d.words[2], d.list[1].words[3], d.grid[2][1], d.def[5] = 11, 22, 33, 44, 55
	return d
}

func (k *key) half() []byte { return k[:20] }

func collect() {
	for i := 0; i < 3; i++ {
		runtime.GC()
		time.Sleep(5 * time.Millisecond)
	}
}

// watch makes an object, takes something of it, and drops the object: the finalizer must wait for what was taken.
type kept[T, K any] struct {
	k, k2 K
	w     weak.Pointer[T]
}

func watch[T, K any](name string, make func() *T, take func(*T) K, use func(K) any) {
	var fin, clean atomic.Int32
	h := new(kept[T, K])
	each := func(f func()) {
		done := channel()
		go func() { f(); close(done) }()
		<-done
	}
	each(func() {
		p := make()
		runtime.SetFinalizer(p, func(*T) { fin.Add(1) })
		h.w = weak.Make(p)
		h.k = take(p)
	})
	each(func() {
		p := make()
		runtime.AddCleanup(p, func(n int32) { clean.Add(n) }, 1)
		h.k2 = take(p)
	})
	collect()
	each(func() {
		fmt.Println(name, "held:", fin.Load(), clean.Load(), h.w.Value() == nil, "value:", use(h.k), use(h.k2))
	})
	each(func() { *h = kept[T, K]{w: h.w} })
	collect()
	each(func() { fmt.Println(name, "dropped:", fin.Load(), clean.Load(), h.w.Value() == nil) })
}

func channel() chan struct{} { return make(chan struct{}) }

func val[T any](p *T) any { return *p }
func at[T any](s []T) any { return s[0] }

func main() {
	watch("slice", newDeep, func(d *deep) []byte { return d.data[1:] }, at[byte])
	watch("element", newDeep, func(d *deep) *byte { return &d.data[1] }, val[byte])
	watch("embedded", newDeep, func(d *deep) []int64 { return d.words[2:] }, at[int64])
	watch("array in an array", newDeep, func(d *deep) []int64 { return d.list[1].words[3:] }, at[int64])
	watch("row", newDeep, func(d *deep) []byte { return d.grid[2][1:] }, at[byte])
	watch("defined array", newDeep, func(d *deep) []byte { return d.def.half()[5:] }, at[byte])
	watch("untouched", func() *deep { return new(deep) }, func(d *deep) []byte { return d.def[4:] }, at[byte])
	watch("whole array", func() *[3][32]byte { return new([3][32]byte) }, func(g *[3][32]byte) []byte { return g[2][:] }, at[byte])
	watch("of a slice", func() *deep { return &make([]deep, 2)[0] }, func(d *deep) []byte { return d.grid[1][:] }, at[byte])

	// A store after the finalizer is set goes into the same arrays.
	watch("row stored", newDeep, func(d *deep) []byte { d.grid[2] = [32]byte{9}; return d.grid[2][:] }, at[byte])
	watch("all stored", newDeep, func(d *deep) []byte { *d = deep{def: key{8}}; return d.def[:] }, at[byte])

	// Arrays of length zero keep nothing: they have no memory, in no object.
	watch("zero length", func() *hollow { return &hollow{n: 1} }, func(h *hollow) int { return len(h.z[:]) + h.n }, func(n int) any { return n })
	watch("beside one", func() *hollow { return new(hollow) }, func(h *hollow) []byte { return h.data[3:] }, at[byte])

	// A copy is another object, and what is not taken keeps nothing.
	watch("copied", newDeep, func(d *deep) []byte { c := *d; return c.grid[2][1:] }, at[byte])
	watch("nothing", newDeep, func(d *deep) int { return d.id }, func(n int) any { return n })
}
