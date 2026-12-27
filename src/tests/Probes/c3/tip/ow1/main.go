package main

import (
	"fmt"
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

func newBuf() *buf {
	b := &buf{name: "n"}
	copy(b.data[:], "hello")
	return b
}
func newDeep() *deep {
	d := &deep{id: 1}
	d.words[2] = 22
	d.list[1].words[3] = 33
	d.grid[2][1] = 44
	d.def[5] = 55
	return d
}

func main() {
	watch("slice", newBuf, func(b *buf) []byte { return b.data[:5] }, func(s []byte) any { return string(s) })
	watch("element", newBuf, func(b *buf) *byte { return &b.data[1] }, func(p *byte) any { return *p })
	watch("field", newBuf, func(b *buf) *string { return &b.name }, func(p *string) any { return *p })
	watch("array", newBuf, func(b *buf) *[64]byte { return &b.data }, func(p *[64]byte) any { return p[0] })
	watch("embedded", newDeep, func(d *deep) []int64 { return d.words[:] }, func(s []int64) any { return s[2] })
	watch("embedded itself", newDeep, func(d *deep) *in { return &d.in }, func(p *in) any { return p.words[2] })
	watch("array of structs", newDeep, func(d *deep) *in { return &d.list[1] }, func(p *in) any { return p.words[3] })
	watch("array in an array", newDeep, func(d *deep) []int64 { return d.list[1].words[3:] }, func(s []int64) any { return s[0] })
	watch("grid row", newDeep, func(d *deep) []byte { return d.grid[2][:] }, func(s []byte) any { return s[1] })
	watch("grid rows", newDeep, func(d *deep) [][32]byte { return d.grid[1:] }, func(s [][32]byte) any { return s[1][1] })
	watch("defined array", newDeep, func(d *deep) []byte { return d.def.half() }, func(s []byte) any { return s[5] })
	watch("whole array", func() *[64]byte { return &[64]byte{7} }, func(p *[64]byte) []byte { return p[:3] }, func(s []byte) any { return s[0] })
	watch("of a slice", func() *buf { s := make([]buf, 3); s[0].data[0] = 'x'; return &s[0] }, func(b *buf) []byte { return b.data[:1] }, func(s []byte) any { return string(s) })
	watch("zero", func() *buf { return new(buf) }, func(b *buf) []byte { return b.data[:1] }, func(s []byte) any { return s[0] })
	watch("assigned later", newBuf, func(b *buf) []byte { b.data = [64]byte{'Q'}; return b.data[:1] }, func(s []byte) any { return string(s) })
	watch("stored whole", newBuf, func(b *buf) []byte { *b = buf{data: [64]byte{'R'}}; return b.data[:1] }, func(s []byte) any { return string(s) })
	watch("stored from another", newBuf, func(b *buf) []byte { o := newBuf(); *b = *o; b.data[0] = 'j'; return b.data[:5] }, func(s []byte) any { return string(s) })
	watch("nothing taken", newDeep, func(d *deep) int { return d.id }, func(n int) any { return n })
}
