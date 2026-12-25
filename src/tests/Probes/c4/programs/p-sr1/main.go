package main

import (
	"fmt"
	"reflect"
	"slices"
	"sync/atomic"
	"unsafe"

	"sr1/lib"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", fmt.Sprint(r)[:min(len(fmt.Sprint(r)), 90)])
		}
	}()
	fmt.Println(n, f())
}

type hold struct {
	a [3]int
	n int
}
type obj struct{ f func(int) string }

func (o *obj) reset() int { o.f = func(int) string { return "new" }; return 1 }

func box1[T any]() any { type box[K any] struct{ k K }; return box[int]{1} }
func ptr1[T any]() any { type p []T; return p(nil) }

type G[T any] struct{ V T }

func as[T any](v any) bool   { _, ok := v.(T); return ok }
func asS[T any](v any) bool  { _, ok := v.([]T); return ok }

type sf struct {
	A, B int
}
type sfr struct {
	A, B int
	N    string
}
type sfb struct{ A, B bool }
type sfe struct{ sf }

type M interface{ Mm() string }
type vm struct{ n int }

func (v vm) Mm() string { return "x" }

type conn struct{ n int; hits atomic.Int64 }
type session struct{ *conn }
type handler struct{ session }
type blank struct {
	a int
	_ [2]int
}

func r1() any  { return struct{ X, Y int }{1, 2} }
func r2() any  { return struct{ X, Y int }{1, 2} }
func r1p() any { return &struct{ X int }{1} }
func r1n() any { return struct{ L []struct{ N int } }{[]struct{ N int }{{1}}} }

func main() {
	d := [3]int{7, 8, 9}
	var a [3]int
	a, a[0] = d, 10
	fmt.Println(a)
	h := &hold{}
	h.a, h.a[0] = d, 10
	fmt.Println(h.a)
	var hh hold
	hh, hh.n = hold{}, 10
	fmt.Println(hh.n)
	a = [3]int{}
	a[0], a = 10, d
	fmt.Println(a)
	o := &obj{f: func(int) string { return "old" }}
	fmt.Println(o.f(o.reset()))
	fmt.Println(box1[int]() == box1[string]())
	fmt.Printf("%T %T\n", box1[int](), ptr1[int]())

	fmt.Println(lib.As[[4]int]([3]int{}), as[[4]int]([3]int{}), asS[[4]int]([][3]int{{}}))
	var v any = G[[2]int]{}
	_, ok := v.(G[[3]int])
	fmt.Println(ok)
	cc := make(chan [3]int)
	close(cc)
	v = <-cc
	_, ok = v.([2]int)
	fmt.Println(ok)
	v = [][][3]int{nil}
	_, ok = v.([][][2]int)
	fmt.Println(ok)
	v = map[string]map[[2]int]bool{}
	_, ok = v.(map[string]map[[3]int]bool)
	fmt.Println(ok)
	var nf func([2]int)
	v = nf
	_, ok = v.(func([3]int))
	fmt.Println(ok)

	var s [][2]int
	s = slices.Grow(s, 4)[:2]
	try("grow", func() any { s[0][1] = 5; return s })

	r := sfr{1, 2, "n"}
	try("view ref", func() any { return (*[2]int)(unsafe.Pointer(&r.A))[1] })
	b := sfb{true, true}
	try("view bool", func() any { return (*[2]bool)(unsafe.Pointer(&b.A))[1] })
	e := sfe{sf{1, 2}}
	try("view prom", func() any { return (*[2]int)(unsafe.Pointer(&e.A))[1] })
	ps := []sf{{1, 2}}
	try("view elem", func() any { return (*[2]int)(unsafe.Pointer(&ps[0].A))[1] })

	_, ok = lib.Load().([]struct{ N int })
	_, ok2 := lib.LoadM().([]struct{ M int })
	_, ok3 := lib.Map().(map[string]struct{ N int })
	fmt.Println(ok, ok2, ok3)
	_, ok = r1().(struct{ X, Y int })
	_, ok2 = r1p().(*struct{ X int })
	fmt.Println(ok, ok2, r1() == r2(), reflect.TypeOf(r1()) == reflect.TypeOf(r2()), reflect.DeepEqual(r1(), r2()))
	try("nested", func() any { x, ok := r1n().(struct{ L []struct{ N int } }); return fmt.Sprint(x, ok) })
	fmt.Println(reflect.ValueOf(lib.F()).Pointer() == reflect.ValueOf(lib.Pick[int, struct{ A int }]).Pointer())
	t1, t2 := vm{1}, vm{2}
	f1, f2 := t1.Mm, t2.Mm
	fmt.Println(reflect.ValueOf(f1).Pointer() == reflect.ValueOf(f2).Pointer())
	try("nil value method", func() any { var p *vm; var s M = p; return s.Mm() })

	var hd handler
	try("nil embed", func() any { p := &hd.n; return p == nil })
	try("nil embed mv", func() any { f := hd.hits.Add; return f == nil })
	hp := &handler{}
	try("nil embed ptr", func() any { p := &hp.n; return p == nil })
	var bl blank
	fmt.Println(bl, blank{}, *new(blank))
	fmt.Println(reflect.TypeOf(map[string]<-chan int{}), reflect.TypeOf([]<-chan int{}), reflect.TypeOf((<-chan int)(nil)))
	m := map[string]<-chan int{}
	try("setmap", func() any { reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("a"), reflect.ValueOf((<-chan int)(make(chan int)))); return len(m) })
	try("append", func() any { return reflect.Append(reflect.ValueOf([]<-chan int{}), reflect.ValueOf((<-chan int)(make(chan int)))).Len() })

	var mm [3][2]int32
	try("us rows", func() any { return len(unsafe.Slice(&mm[0][0], 6)) })
	n := 1
	x := &n
	try("us ptr", func() any { return len(unsafe.Slice(&x, 1)) })
	a2 := [2]int{1, 2}
	try("us arr", func() any { return unsafe.Slice(&a2, 1) })
	pr := []*int{x}
	try("us num", func() any { p := uintptr(unsafe.Pointer(&pr[0])); return len(unsafe.Slice((**int)(unsafe.Pointer(p)), 1)) })
	st := struct {
		seq, two uint32
		s        string
	}{seq: 1}
	try("us field", func() any { return unsafe.Slice((*byte)(unsafe.Pointer(&st.seq)), 4) })
	try("us two", func() any { return unsafe.Slice((*byte)(unsafe.Pointer(&st.seq)), 8) })
	k := uint64(0x0102030405060708)
	bs := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)
	try("ap conv", func() any { return len((*[4]byte)(bs)) })
	try("ap kept", func() any { p := (*[4]byte)(unsafe.Pointer(&bs[2])); return p[0] })
	try("ap wk", func() any { q := bs[:4:4]; return q[0] })
	try("ap val", func() any { return *(*[4]byte)(bs) })
	func() { try("neg cap", func() any { return cap(mk[[]int](2, -1)) }) }()
	try("zero T", func() any { return zs[[2]int]() })
}

func mk[S ~[]E, E any](n, c int) S { return make(S, n, c) }
func zs[T any]() any             { x := make([]T, 1); return x[0] }
