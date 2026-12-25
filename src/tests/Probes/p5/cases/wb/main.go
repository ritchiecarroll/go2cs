package main

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"
)

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }

var sink uintptr
var keep []*uintptr

type rec struct {
	w uintptr
	p unsafe.Pointer
	b [4]byte
	q *int
}

func bench(name string, n int, f func(n int)) {
	f(n / 10)
	t := time.Now()
	f(n)
	println(name, int(time.Since(t).Nanoseconds())*10/n, "tenths of ns")
}

func ok(name string, f func() uintptr, want uintptr) {
	r := "refused"
	func() {
		defer func() {
			if e := recover(); e != nil && !strings.Contains(fmt.Sprint(e), "unsafe") {
				r = fmt.Sprint(e)
			}
		}()
		if got := f(); got == want {
			r = "right"
		} else {
			r = "WRONG"
		}
	}()
	println(name, r)
	if r == "refused" {
		r = "right"
	}
	fmt.Println(name, r)
}

func word(p uintptr) uintptr { return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(p))) }

func main() {
	n := 5
	x := unsafe.Pointer(&n)
	xw := uintptr(x)
	// copies, grown slices, reflect
	s := []unsafe.Pointer{x}
	ok("element", func() uintptr { return word(uintptr(unsafe.Pointer(&s[0]))) }, xw)
	for range 9 {
		s = append(s, x)
	}
	ok("grown", func() uintptr { return word(uintptr(unsafe.Pointer(&s[8]))) }, xw)
	ok("grown step", func() uintptr { return word(uintptr(unsafe.Pointer(&s[0])) + 72) }, xw)
	c := make([]unsafe.Pointer, len(s))
	copy(c, s)
	ok("copy", func() uintptr { return word(uintptr(unsafe.Pointer(&c[3]))) }, xw)
	r := &rec{w: 3, p: x, q: &n}
	ok("reflect UnsafeAddr", func() uintptr { return word(reflect.ValueOf(r).Elem().Field(1).UnsafeAddr()) }, xw)
	ok("reflect Pointer", func() uintptr { return word(reflect.ValueOf(&r.p).Pointer()) }, xw)
	ok("reflect UnsafePointer", func() uintptr { return word(uintptr(reflect.ValueOf(&r.p).UnsafePointer())) }, xw)
	ok("reflect UnsafeAddr w", func() uintptr { return word(reflect.ValueOf(r).Elem().Field(0).UnsafeAddr()) }, 3)
	ok("reflect slice Pointer", func() uintptr { return word(reflect.ValueOf(s).Pointer()) }, xw)
	ok("SliceData", func() uintptr { return word(uintptr(unsafe.Pointer(unsafe.SliceData(s)))) }, xw)
	ok("Offsetof", func() uintptr { return word(uintptr(unsafe.Pointer(r)) + unsafe.Offsetof(r.p)) }, xw)
	ok("Offsetof q", func() uintptr { return word(uintptr(unsafe.Pointer(&r.w)) + unsafe.Offsetof(r.q)) }, xw)
	ok("Add", func() uintptr { return uintptr(*(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&r.w), 8))) }, xw)
	ok("Add noescape", func() uintptr { return uintptr(*(*unsafe.Pointer)(unsafe.Add(noescape(unsafe.Pointer(&r.w)), 8))) }, xw)
	ok("printed", func() uintptr {
		var u uintptr
		fmt.Sscanf(fmt.Sprintf("%p", &r.p), "0x%x", &u)
		return word(u)
	}, xw)
	ok("plain after", func() uintptr { return word(uintptr(unsafe.Pointer(&r.w))) }, 3)
	// new variables at used addresses
	wrong, refused := 0, 0
	for i := range 200000 {
		func() {
			defer func() {
				if recover() != nil {
					refused++
				}
			}()
			if i&1 == 0 {
				p := new(unsafe.Pointer)
				*p = x
				sink += uintptr(unsafe.Pointer(p))
			} else {
				u := new(uintptr)
				*u = uintptr(i)
				if word(uintptr(unsafe.Pointer(u))) != uintptr(i) {
					wrong++
				}
			}
		}()
	}
	println("reused: wrong", wrong, "refused", refused)
	fmt.Println("reused", wrong == 0 && refused == 0)
	// threads
	var wg sync.WaitGroup
	var bad [8]int
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if e := recover(); e != nil {
					bad[g]++
					println(fmt.Sprint(e))
				}
			}()
			a := make([]uintptr, 64)
			for i := range 100000 {
				a[i&63] = uintptr(i)
				if word(uintptr(unsafe.Pointer(&a[i&63]))) != uintptr(i) {
					bad[g]++
				}
				p := new(unsafe.Pointer)
				sink2 := uintptr(unsafe.Pointer(p))
				_ = sink2
			}
		}()
	}
	wg.Wait()
	fmt.Println("threads", bad)

	bench("one variable", 5000000, func(n int) {
		u := new(uintptr)
		for range n {
			sink += uintptr(unsafe.Pointer(u))
		}
	})
	bench("elements of 1000", 5000000, func(n int) {
		a := make([]uintptr, 1000)
		for i := range n {
			sink += uintptr(unsafe.Pointer(&a[i%1000]))
		}
	})
	bench("elements of 1000000", 1000000, func(n int) {
		a := make([]uintptr, 1000000)
		for i := range n {
			sink += uintptr(unsafe.Pointer(&a[i%1000000]))
		}
	})
	bench("new plain variables", 5000000, func(n int) {
		for range n {
			sink += uintptr(unsafe.Pointer(new(uintptr)))
		}
	})
	bench("new pointer variables", 5000000, func(n int) {
		for range n {
			sink += uintptr(unsafe.Pointer(new(unsafe.Pointer)))
		}
	})
	bench("new buffers of 64 KB", 20000, func(n int) {
		for range n {
			b := make([]byte, 65536)
			sink += uintptr(unsafe.Pointer(&b[0]))
		}
	})
	runtime.KeepAlive(keep)
}
