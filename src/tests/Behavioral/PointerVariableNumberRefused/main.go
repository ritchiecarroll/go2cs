package main

// The number of a variable that holds a pointer, converted back: `p := unsafe.Pointer(uintptr(unsafe.Pointer(&x)))`, and the
// helper that hides a pointer from Go's escape analysis, called where the converter does not see through it. The word there is
// a .NET reference. A load or a store through such a number is right or panics by name, and never answers another word nor
// writes over the reference: that is what `sure` prints. The lines after them read and write such a variable without the
// number, or a plain word through its number, and are right.

import (
	"fmt"
	"reflect"
	"runtime"
	"sync/atomic"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

var hide = noescape

func typed[T any](p *T) *T { x := uintptr(unsafe.Pointer(p)); return (*T)(unsafe.Pointer(x ^ 0)) }

type node struct{ v int64 }

type holder struct {
	w uintptr
	p unsafe.Pointer
	n *node
}

type field struct {
	n int64
	p unsafe.Pointer
	s string
}

var global unsafe.Pointer

func collect() {
	for range 3 {
		runtime.GC()
	}
}

// sure prints whether f was right, a panic by name included.
func sure(name string, f func() bool) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "right or refused:", true)
		}
	}()
	fmt.Println(name, "right or refused:", f())
}

func value(w unsafe.Pointer) int64 { return *(*int64)(w) }

func main() {
	a1, a2 := int64(11), int64(12)
	x := unsafe.Pointer(&a1)
	sure("one expression", func() bool {
		return value(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&x))))) == 11
	})
	sure("the pointer kept", func() bool {
		p := unsafe.Pointer(uintptr(unsafe.Pointer(&x)))
		return value(*(*unsafe.Pointer)(p)) == 11
	})
	sure("noescape kept", func() bool { p := noescape(unsafe.Pointer(&x)); return value(*(*unsafe.Pointer)(p)) == 11 })
	sure("func value", func() bool { return value(*(*unsafe.Pointer)(hide(unsafe.Pointer(&x)))) == 11 })
	sure("the number kept", func() bool {
		u := uintptr(unsafe.Pointer(&x))
		runtime.GC()
		return value(*(*unsafe.Pointer)(unsafe.Pointer(u))) == 11
	})
	i, n := &a1, &node{21}
	sure("a *int64", func() bool { p := noescape(unsafe.Pointer(&i)); return value(*(*unsafe.Pointer)(p)) == 11 })
	sure("a *node", func() bool { p := noescape(unsafe.Pointer(&n)); return (*node)(*(*unsafe.Pointer)(p)).v == 21 })
	h := &holder{1, x, n}
	sure("a field", func() bool { p := noescape(unsafe.Pointer(&h.p)); return value(*(*unsafe.Pointer)(p)) == 11 })
	es := []unsafe.Pointer{x, x, x}
	sure("an element", func() bool { p := noescape(unsafe.Pointer(&es[1])); return value(*(*unsafe.Pointer)(p)) == 11 })
	global = x
	sure("a global", func() bool { p := noescape(unsafe.Pointer(&global)); return value(*(*unsafe.Pointer)(p)) == 11 })
	sure("atomic load", func() bool { return value(atomic.LoadPointer((*unsafe.Pointer)(hide(unsafe.Pointer(&x))))) == 11 })
	// The same with a collection between the number and its use, and stores, whatever is stored: a field between plain words.
	for _, between := range []func(){func() {}, collect} {
		f := &field{7, x, "s"}
		p := unsafe.Pointer(uintptr(unsafe.Pointer(&f.p)))
		q := (*unsafe.Pointer)(p)
		between()
		sure("through the load", func() bool { *(*int64)(*(*unsafe.Pointer)(p)) = 9; return a1 == 9 })
		a1 = 11
		sure("a store", func() bool { *(*unsafe.Pointer)(p) = unsafe.Pointer(&a2); return value(f.p) == 12 })
		f.p = x
		sure("a store of a number", func() bool { *(*unsafe.Pointer)(p) = unsafe.Pointer(uintptr(1234)); return uintptr(f.p) == 1234 })
		f.p = x
		sure("a store of nil", func() bool { *(*unsafe.Pointer)(p) = nil; return f.p == nil })
		f.p = x
		sure("atomic load of the field", func() bool { return value(atomic.LoadPointer(q)) == 11 })
		sure("atomic store of nil", func() bool { atomic.StorePointer(q, nil); return f.p == nil })
		f.p = x
		sure("swap", func() bool { return value(atomic.SwapPointer(q, nil)) == 11 && f.p == nil })
		f.p = x
		sure("compare and swap", func() bool { return atomic.CompareAndSwapPointer(q, x, nil) && f.p == nil })
		f.p = x
		collect()
		fmt.Println("the field and its neighbours", f.n, value(f.p), f.s)
	}
	sure("converted twice", func() bool {
		p := unsafe.Pointer(uintptr(unsafe.Pointer(uintptr(unsafe.Pointer(&h.p)))))
		return value(*(*unsafe.Pointer)(p)) == 11
	})
	sure("the old array of a grown slice", func() bool {
		xs := []unsafe.Pointer{x, unsafe.Pointer(&a2)}
		u, old := uintptr(unsafe.Pointer(&xs[1])), xs
		xs = append(xs, nil, nil)
		*(*unsafe.Pointer)(unsafe.Pointer(u)) = nil
		return old[1] == nil && xs[1] != nil
	})
	m, c := map[string]int{"a": 3}, make(chan int, 4)
	mw, cw := *(*unsafe.Pointer)(unsafe.Pointer(&m)), *(*unsafe.Pointer)(unsafe.Pointer(&c))
	sure("a map's word", func() bool { return (*(*map[string]int)(hide(unsafe.Pointer(&mw))))["a"] == 3 })
	sure("a channel's word", func() bool { return cap(*(*chan int)(hide(unsafe.Pointer(&cw)))) == 4 })
	collect()

	fmt.Println("direct", value(*(*unsafe.Pointer)(unsafe.Pointer(&x))), value(x), value(h.p), value(es[1]), value(global))
	fmt.Println("noescape in one expression", value(*(*unsafe.Pointer)(noescape(unsafe.Pointer(&x)))))
	q := (*unsafe.Pointer)(noescape(unsafe.Pointer(&x)))
	fmt.Println("pointer to the variable", value(*q), value(atomic.LoadPointer(q)))
	y := x
	q = (*unsafe.Pointer)(noescape(unsafe.Pointer(&y)))
	*q = unsafe.Pointer(&a2)
	fmt.Println("stored", value(y))
	fmt.Println("swapped", value(atomic.SwapPointer(q, unsafe.Pointer(&a1))), value(y))
	fmt.Println("compared", atomic.CompareAndSwapPointer(q, unsafe.Pointer(&a2), nil), atomic.CompareAndSwapPointer(q, unsafe.Pointer(&a1), unsafe.Pointer(&a2)), value(y))
	*q = nil
	fmt.Println("nil", y == nil)
	set := func(q *unsafe.Pointer, w unsafe.Pointer) { collect(); *q = w }
	set(&h.p, unsafe.Pointer(&a2))
	set(&es[2], nil)
	fmt.Println("a field and an element", value(h.p), es[2] == nil)
	fmt.Println("arithmetic in one expression", value(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(h)) + unsafe.Offsetof(h.p)))),
		value(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&es[0])) + 8))))
	fmt.Println("reflect", value(*(*unsafe.Pointer)(unsafe.Pointer(reflect.ValueOf(h).Elem().Field(1).UnsafeAddr()))),
		value(*(*unsafe.Pointer)(unsafe.Pointer(reflect.ValueOf(&h.p).Pointer()))), value(*(*unsafe.Pointer)(reflect.ValueOf(&h.p).UnsafePointer())))
	fmt.Println("a generic noescape", value(*typed(&h.p)))
	fmt.Println("a *int64 in one expression", value(*(*unsafe.Pointer)(noescape(unsafe.Pointer(&i)))))

	w := []uintptr{1, 2, 3}
	p := unsafe.Pointer(uintptr(unsafe.Pointer(&w[1])))
	fmt.Println("a word", uintptr(*(*unsafe.Pointer)(p)))
	*(*unsafe.Pointer)(hide(unsafe.Pointer(&w[2]))) = nil
	fmt.Println("a word stored", w)
	long := make([]uintptr, 300)
	long[299] = 6
	fmt.Println("a word at the end of a slice", uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(hide(unsafe.Pointer(&long[0]))) + 299*8))))

	// A plain word that no number was taken for, the ones of other variables taken around it: read out of the slice's header.
	var others [8][]unsafe.Pointer
	big := make([]uintptr, 1<<16)
	big[1] = 11
	for round := range 3 {
		for i := range others {
			others[i] = []unsafe.Pointer{x, x}
			hide(unsafe.Pointer(&others[i][0]))
		}
		q := (*unsafe.Pointer)(unsafe.Pointer((*reflect.SliceHeader)(unsafe.Pointer(&big)).Data + 8))
		fmt.Println("a word by the header", round, uintptr(atomic.LoadPointer(q)), uintptr(*q))
		atomic.StorePointer(q, unsafe.Pointer(uintptr(22)))
		fmt.Println(big[1], uintptr(atomic.SwapPointer(q, unsafe.Pointer(uintptr(23)))), atomic.CompareAndSwapPointer(q, unsafe.Pointer(uintptr(23)), unsafe.Pointer(uintptr(24))), big[1])
		*q = unsafe.Pointer(uintptr(11))
		fmt.Println(big[1])
		hide(unsafe.Pointer(&big[round]))
		collect()
	}

	pair := two{4, 5}
	var b [32]byte
	b[8] = 5
	fmt.Println("a word of bytes", uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(hide(unsafe.Pointer(&b))) + 8))))
	fmt.Println("a word of a struct", uintptr(*(*unsafe.Pointer)(hide(unsafe.Pointer(&pair.a)))))
	fmt.Println("a map", (*(*map[string]int)(hide(unsafe.Pointer(&m))))["a"], cap(*(*chan int)(hide(unsafe.Pointer(&c)))))
	runtime.KeepAlive(w)
}

type two struct{ a, b uintptr }
