// How the cost of an append and of a load through a viewed slice grows with the slice.
package main

import (
	"fmt"
	"time"
	"unsafe"
)

type pointer struct{ p unsafe.Pointer }
type sub struct{ id int64 }
type msg struct{ subs []*sub }

func (p pointer) PointerSlice() []pointer { return *(*[]pointer)(p.p) }
func (p pointer) AppendPointerSlice(v pointer) {
	*(*[]pointer)(p.p) = append(*(*[]pointer)(p.p), v)
}

func main() {
	check := int64(0)
	line := "ms:"
	for _, n := range []int{25000, 50000, 100000, 200000, 400000} {
		x, y, z := &msg{}, &msg{}, &msg{}
		t0 := time.Now()
		for i := 0; i < n; i++ {
			x.subs = append(x.subs, &sub{int64(i)})
		}
		t1 := time.Now()
		f := pointer{unsafe.Pointer(&y.subs)}
		for i := 0; i < n; i++ {
			f.AppendPointerSlice(pointer{unsafe.Pointer(&sub{int64(i)})})
		}
		t2 := time.Now()
		for _, s := range f.PointerSlice() {
			check += (*sub)(s.p).id
		}
		t3 := time.Now()
		g := pointer{unsafe.Pointer(&z.subs)}
		for i := 0; i < n/100; i++ {
			g.AppendPointerSlice(pointer{unsafe.Pointer(&sub{int64(i)})})
			check += int64(len(g.PointerSlice()))
		}
		t4 := time.Now()
		check += int64(len(x.subs) + len(y.subs))
		line += fmt.Sprint(" n=", n, " field ", t1.Sub(t0).Milliseconds(), " view ", t2.Sub(t1).Milliseconds(), " range ", t3.Sub(t2).Milliseconds(), " append+load n/100 ", t4.Sub(t3).Milliseconds(), ";")
	}
	fmt.Println(check)
	fmt.Println(line)
}
