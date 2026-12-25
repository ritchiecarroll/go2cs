package main

// The number of a pointer to something that holds a pointer: `x := uintptr(p); return unsafe.Pointer(x ^ 0)`, the helper that
// hides a pointer from Go's escape analysis (internal/abi.NoEscape, reflect2, segmentio/encoding), given the address of a pointer
// variable, a field or an element. A .NET reference is no word of Go's, so the number is not an address here: it converts back
// to the pointer it was made from, also after a collection. Each line reads or writes through such a number, for a pointer
// variable, a field and an element first and for plain words after them, which keep the addresses they have.

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

type node struct {
	n    int
	next *node
	w    uintptr
	any  any
	p    unsafe.Pointer
	name string
}

type three struct{ a, b, c uintptr }

var global [4]uintptr
var globalPtr unsafe.Pointer
var globalNode node

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 200 {
				s = s[:200]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	f()
}

func gc() {
	for range 3 {
		runtime.GC()
	}
}

func num(p unsafe.Pointer) uintptr { return uintptr(p) }

func main() {
	f := noescape
	n := 7
	pp := unsafe.Pointer(&n)
	try("var load", func() { fmt.Println("var load", *(*int)(*(*unsafe.Pointer)(f(unsafe.Pointer(&pp))))) })
	try("var load gc", func() { q := f(unsafe.Pointer(&pp)); gc(); fmt.Println("var load gc", *(*int)(*(*unsafe.Pointer)(q))) })
	try("var number gc", func() {
		x := num(unsafe.Pointer(&pp))
		gc()
		fmt.Println("var number gc", x == num(unsafe.Pointer(&pp)), *(*int)(*(*unsafe.Pointer)(unsafe.Pointer(x))))
	})
	try("var store", func() {
		m := 8
		var q unsafe.Pointer
		*(*unsafe.Pointer)(f(unsafe.Pointer(&q))) = unsafe.Pointer(&m)
		gc()
		fmt.Println("var store", *(*int)(q))
	})
	try("typed", func() { q := &n; fmt.Println("typed", **(**int)(f(unsafe.Pointer(&q)))) })
	try("typed number", func() {
		q := &n
		x := uintptr(unsafe.Pointer(&q))
		gc()
		**(**int)(unsafe.Pointer(x)) = 7
		fmt.Println("typed number", **(**int)(unsafe.Pointer(x)), *(**int)(unsafe.Pointer(x)) == q)
	})
	try("typed store", func() { m := 9; q := &n; *(**int)(f(unsafe.Pointer(&q))) = &m; gc(); fmt.Println("typed store", *q) })
	try("typed as word", func() { q := &n; fmt.Println("typed as word", *(*int)(*(*unsafe.Pointer)(f(unsafe.Pointer(&q))))) })
	try("map", func() {
		m := map[string]int{"a": 3}
		fmt.Println("map", (*(*map[string]int)(f(unsafe.Pointer(&m))))["a"])
	})
	try("chan", func() { c := make(chan int, 1); c <- 4; fmt.Println("chan", <-*(*chan int)(f(unsafe.Pointer(&c)))) })
	try("any", func() { var v any = 5; fmt.Println("any", *(*any)(f(unsafe.Pointer(&v)))) })
	try("string", func() { s := "str"; fmt.Println("string", *(*string)(f(unsafe.Pointer(&s)))) })
	try("slice", func() { s := []int{1, 2}; *(*[]int)(f(unsafe.Pointer(&s))) = []int{3}; gc(); fmt.Println("slice", s) })
	try("func", func() { g := func() int { return 6 }; fmt.Println("func", (*(*func() int)(f(unsafe.Pointer(&g))))()) })
	nd := &node{n: 1, w: 2, any: 3, p: pp, name: "nd"}
	nd.next = nd
	try("struct", func() {
		fmt.Println("struct", (*node)(f(unsafe.Pointer(nd))).name, (*node)(f(unsafe.Pointer(nd))) == nd)
	})
	try("struct first", func() { fmt.Println("struct first", *(*int)(f(unsafe.Pointer(nd)))) })
	try("struct value", func() { v := *nd; fmt.Println("struct value", (*node)(f(unsafe.Pointer(&v))).n) })
	try("field int", func() { fmt.Println("field int", *(*int)(f(unsafe.Pointer(&nd.n)))) })
	try("field uintptr", func() {
		*(*uintptr)(f(unsafe.Pointer(&nd.w))) = 20
		fmt.Println("field uintptr", nd.w, *(*uintptr)(f(unsafe.Pointer(&nd.w))))
	})
	try("field uintptr word", func() { fmt.Println("field uintptr word", uintptr(*(*unsafe.Pointer)(f(unsafe.Pointer(&nd.w))))) })
	try("field ptr", func() { fmt.Println("field ptr", *(**node)(f(unsafe.Pointer(&nd.next))) == nd) })
	try("field unsafe", func() { fmt.Println("field unsafe", *(*int)(*(*unsafe.Pointer)(f(unsafe.Pointer(&nd.p))))) })
	try("field unsafe store", func() {
		m := 11
		*(*unsafe.Pointer)(f(unsafe.Pointer(&nd.p))) = unsafe.Pointer(&m)
		gc()
		fmt.Println("field unsafe store", *(*int)(nd.p))
	})
	try("field any", func() { fmt.Println("field any", *(*any)(f(unsafe.Pointer(&nd.any)))) })
	try("field string", func() { *(*string)(f(unsafe.Pointer(&nd.name))) = "new"; fmt.Println("field string", nd.name) })
	try("field offset", func() {
		fmt.Println("field offset", *(*uintptr)(unsafe.Pointer(num(unsafe.Pointer(nd)) + unsafe.Offsetof(nd.w))))
	})
	try("field offset ptr", func() {
		fmt.Println("field offset ptr", (*(**node)(unsafe.Pointer(num(unsafe.Pointer(nd)) + unsafe.Offsetof(nd.next)))) == nd)
	})
	es := []*node{nd, {n: 2, name: "two"}, {n: 3}}
	try("elem", func() { fmt.Println("elem", (*(**node)(f(unsafe.Pointer(&es[1])))).name) })
	try("elem gc", func() {
		x := num(unsafe.Pointer(&es[1]))
		gc()
		fmt.Println("elem gc", x == num(unsafe.Pointer(&es[1])), (*(**node)(unsafe.Pointer(x))).name)
	})
	try("elem store", func() { *(**node)(f(unsafe.Pointer(&es[2]))) = es[1]; gc(); fmt.Println("elem store", es[2].name) })
	try("elem step", func() {
		fmt.Println("elem step", (*(**node)(unsafe.Pointer(num(unsafe.Pointer(&es[0])) + 8))).name, num(unsafe.Pointer(&es[2]))-num(unsafe.Pointer(&es[0])))
	})
	us := []unsafe.Pointer{pp, unsafe.Pointer(nd)}
	try("elem unsafe", func() { fmt.Println("elem unsafe", *(*int)(*(*unsafe.Pointer)(f(unsafe.Pointer(&us[0]))))) })
	ss := []string{"x", "y"}
	try("elem string", func() { fmt.Println("elem string", *(*string)(f(unsafe.Pointer(&ss[1])))) })
	ns := []node{{n: 1}, {n: 2, name: "b"}}
	try("elem struct", func() { fmt.Println("elem struct", (*node)(f(unsafe.Pointer(&ns[1]))).name) })
	try("elem struct field", func() { fmt.Println("elem struct field", *(*string)(f(unsafe.Pointer(&ns[1].name)))) })

	// Plain words.
	w := []uintptr{1, 2, 3}
	try("word elem", func() {
		*(*unsafe.Pointer)(f(unsafe.Pointer(&w[1]))) = nil
		fmt.Println("word elem", w, uintptr(*(*unsafe.Pointer)(f(unsafe.Pointer(&w[2])))))
	})
	try("word interior", func() {
		t := three{1, 2, 3}
		fmt.Println("word interior", uintptr(*(*unsafe.Pointer)(unsafe.Pointer(num(unsafe.Pointer(&t)) + 8))))
	})
	try("word bytes", func() {
		var b [32]byte
		b[8] = 5
		fmt.Println("word bytes", uintptr(*(*unsafe.Pointer)(unsafe.Pointer(num(unsafe.Pointer(&b)) + 8))))
	})
	try("word global", func() {
		global[2] = 6
		fmt.Println("word global", uintptr(*(*unsafe.Pointer)(f(unsafe.Pointer(&global[2])))))
	})
	try("word var", func() { v := uintptr(12); fmt.Println("word var", uintptr(*(*unsafe.Pointer)(f(unsafe.Pointer(&v))))) })
	try("word pinned", func() {
		var pin runtime.Pinner
		pin.Pin(&w[0])
		defer pin.Unpin()
		fmt.Println("word pinned", uintptr(*(*unsafe.Pointer)(f(unsafe.Pointer(&w[2])))))
	})
	try("atomic var", func() {
		fmt.Println("atomic var", *(*int)(atomic.LoadPointer((*unsafe.Pointer)(f(unsafe.Pointer(&pp))))))
	})
	try("atomic store", func() {
		m := 13
		atomic.StorePointer((*unsafe.Pointer)(f(unsafe.Pointer(&pp))), unsafe.Pointer(&m))
		gc()
		fmt.Println("atomic store", *(*int)(pp))
	})
	try("atomic word", func() {
		v := uintptr(3)
		atomic.StorePointer((*unsafe.Pointer)(f(unsafe.Pointer(&v))), nil)
		fmt.Println("atomic word", v, atomic.LoadPointer((*unsafe.Pointer)(f(unsafe.Pointer(&v)))) == nil)
	})
	try("global ptr", func() {
		globalPtr = unsafe.Pointer(nd)
		fmt.Println("global ptr", (*node)(*(*unsafe.Pointer)(f(unsafe.Pointer(&globalPtr)))) == nd)
	})
	try("global field", func() {
		globalNode.next = nd
		fmt.Println("global field", *(**node)(f(unsafe.Pointer(&globalNode.next))) == nd)
	})
	try("equal", func() {
		a, b := unsafe.Pointer(nd), unsafe.Pointer(&*nd)
		fmt.Println("equal", num(a) == num(b), uintptr(unsafe.Pointer(nd)) == num(a), uintptr(unsafe.Pointer(&pp)) == num(unsafe.Pointer(&pp)), uintptr(unsafe.Pointer(&es[1])) == num(unsafe.Pointer(&es[1])))
	})
	try("printed", func() {
		fmt.Println("printed", fmt.Sprintf("%p", nd) == fmt.Sprintf("%#x", num(unsafe.Pointer(nd))), fmt.Sprintf("%p", &es[1]) == fmt.Sprintf("%#x", num(unsafe.Pointer(&es[1]))))
	})
	try("field gc", func() {
		y, z := num(unsafe.Pointer(&nd.next)), num(unsafe.Pointer(nd))
		gc()
		churn()
		gc()
		fmt.Println("field gc", *(**node)(unsafe.Pointer(y)) == nd, (*node)(unsafe.Pointer(z)) == nd)
		fmt.Println("field gc again", y == num(unsafe.Pointer(&nd.next)))
	})
	try("elem all gc", func() {
		var xs []uintptr
		for i := range ns {
			xs = append(xs, num(unsafe.Pointer(&ns[i])), num(unsafe.Pointer(&ns[i].name)))
		}
		gc()
		churn()
		gc()
		fmt.Println("elem all gc", (*node)(unsafe.Pointer(xs[0])).n, (*node)(unsafe.Pointer(xs[2])).n, *(*string)(unsafe.Pointer(xs[3])))
	})
	try("local number", func() {
		x := num(unsafe.Pointer(&es))
		gc()
		fmt.Println("local number", len(*(*[]*node)(unsafe.Pointer(x))))
	})
	try("slot swap", func() {
		a, b := unsafe.Pointer(&n), unsafe.Pointer(nd)
		x := (*unsafe.Pointer)(f(unsafe.Pointer(&a)))
		old := atomic.SwapPointer(x, b)
		fmt.Println("slot swap", old == unsafe.Pointer(&n), a == b, atomic.CompareAndSwapPointer(x, b, old), *(*int)(a))
	})
	try("pointer to pointer", func() {
		q := &n
		qq := &q
		fmt.Println("pointer to pointer", ***(***int)(f(unsafe.Pointer(&qq))))
	})
	runtime.KeepAlive(nd)
	runtime.KeepAlive(ns)
	runtime.KeepAlive(es)
}

var sink [][]*node

func churn() {
	for i := range 2000 {
		sink = append(sink, make([]*node, 1+i%50))
	}
	sink = nil
}
