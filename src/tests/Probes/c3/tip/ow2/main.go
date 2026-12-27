package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sync/atomic"
	"time"
	"weak"
)

type buf struct {
	name string
	data [64]byte
}
type in struct{ words [16]int64 }
type deep struct {
	id int
	in
	list [4]in
	grid [3][32]byte
	def  key
}
type key [40]byte

func (k *key) half() []byte { return k[:20] }

func collect() {
	for i := 0; i < 4; i++ {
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
		done := make2()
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

func make2() chan struct{} { return make(chan struct{}) }

func newDeep() *deep {
	d := &deep{id: 1}
	d.words[2] = 22
	d.list[1].words[3] = 33
	d.grid[2][1] = 44
	d.def[5] = 55
	return d
}

type pair struct {
	a, b [32]byte
	p    *[32]byte
	f    func() int
	m    map[string][32]byte
	e    any
}
type gen[T any] struct {
	n    int
	vals [6]T
}

func val[T any](p *T) any        { return *p }
func at[T any](s []T) any        { return s[0] }
func fresh[T any]() *T           { return new(T) }
func local() *deep               { var d deep; return &d }
func byReflect() *deep           { return reflect.New(reflect.TypeFor[deep]()).Interface().(*deep) }
func (d *deep) row(i int) []byte { return d.grid[i][:] }

func main() {
	// Nothing has touched the arrays when the finalizer is set.
	watch("untouched row", fresh[deep], func(d *deep) []byte { return d.grid[2][:] }, at[byte])
	watch("untouched words", fresh[deep], func(d *deep) *int64 { return &d.list[3].words[1] }, val[int64])
	watch("untouched defined", fresh[deep], func(d *deep) []byte { return d.def[4:] }, at[byte])
	watch("local", local, func(d *deep) []byte { return d.row(1) }, at[byte])
	watch("reflect.New", byReflect, func(d *deep) []byte { return d.row(1) }, at[byte])
	watch("element of a slice", func() *deep { return &make([]deep, 2)[0] }, func(d *deep) []byte { return d.row(1) }, at[byte])
	watch("whole grid", func() *[3][32]byte { return new([3][32]byte) }, func(g *[3][32]byte) []byte { return g[2][:] }, at[byte])
	watch("array of structs, whole", func() *[2]deep { return new([2]deep) }, func(g *[2]deep) []byte { return g[1].row(2) }, at[byte])

	// Stores after it.
	watch("row stored", newDeep, func(d *deep) []byte { d.grid[2] = [32]byte{9}; return d.row(2) }, at[byte])
	watch("grid stored", newDeep, func(d *deep) []byte { d.grid = [3][32]byte{1: {8}}; return d.row(1) }, at[byte])
	watch("struct of the list stored", newDeep, func(d *deep) []int64 { d.list[1] = in{[16]int64{7}}; return d.list[1].words[:] }, at[int64])
	watch("list stored", newDeep, func(d *deep) []int64 { d.list = [4]in{2: {[16]int64{6}}}; return d.list[2].words[:] }, at[int64])
	watch("embed stored", newDeep, func(d *deep) []int64 { d.in = in{[16]int64{5}}; return d.words[:] }, at[int64])
	watch("defined stored", newDeep, func(d *deep) []byte { d.def = key{4}; return d.def[:] }, at[byte])
	watch("whole stored", newDeep, func(d *deep) []byte { *d = *newDeep(); return d.row(2)[1:] }, at[byte])
	watch("zero stored", newDeep, func(d *deep) []byte { *d = deep{}; return d.row(2) }, at[byte])
	watch("swapped", func() *pair { return &pair{a: [32]byte{1}, b: [32]byte{2}} }, func(p *pair) []byte { p.a, p.b = p.b, p.a; return p.a[:] }, at[byte])
	watch("by reflect", newDeep, func(d *deep) []byte { reflect.ValueOf(d).Elem().Set(reflect.ValueOf(*newDeep())); return d.row(2)[1:] }, at[byte])
	watch("by copy", newDeep, func(d *deep) []byte { copy(d.grid[:], [][32]byte{{3}}); return d.row(0) }, at[byte])
	watch("through a pointer", newDeep, func(d *deep) []byte { p := &d.grid; *p = [3][32]byte{{2}}; return p[0][:] }, at[byte])
	watch("by range", newDeep, func(d *deep) []byte {
		for i := range d.grid {
			d.grid[i] = [32]byte{byte(i + 1)}
		}
		return d.row(1)
	}, at[byte])
	watch("generic", fresh[gen[in]], func(g *gen[in]) *int64 { g.vals[2] = in{[16]int64{11}}; return &g.vals[2].words[0] }, val[int64])
	watch("generic arrays", fresh[gen[[64]byte]], func(g *gen[[64]byte]) []byte { g.vals[5] = [64]byte{12}; return g.vals[5][:] }, at[byte])

	// What another object holds does not keep this one.
	watch("another's array", func() *pair { return &pair{p: new([32]byte), m: map[string][32]byte{}} }, func(p *pair) []byte { return p.p[:] }, at[byte])
	watch("copied out", newDeep, func(d *deep) []byte { g := d.grid; return g[2][1:] }, at[byte])
	watch("copied whole", newDeep, func(d *deep) []byte { c := *d; return c.row(2)[1:] }, at[byte])
}
