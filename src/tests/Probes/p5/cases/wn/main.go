package main

import (
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"unsafe"
)

var n1, n2 = 7, 8

func str(s string) string { return string([]byte(s)) }
type s_uptr struct {
	w uintptr
	x unsafe.Pointer
	z int
}

var g_uptr unsafe.Pointer = unsafe.Pointer(&n1)
type s_ptr struct {
	w uintptr
	x *int
	z int
}

var g_ptr *int = &n1
type s_map struct {
	w uintptr
	x map[string]int
	z int
}

var g_map map[string]int = map[string]int{"a":1}
type s_chan struct {
	w uintptr
	x chan int
	z int
}

var g_chan chan int = make(chan int,1)
type s_func struct {
	w uintptr
	x func() int
	z int
}

var g_func func() int = func() int { return n1 }
type s_string struct {
	w uintptr
	x string
	z int
}

var g_string string = str("one")
type s_slice struct {
	w uintptr
	x []int
	z int
}

var g_slice []int = []int{1}
type s_uintptr struct {
	w uintptr
	x uintptr
	z int
}

var g_uintptr uintptr = 17
type s_nilptr struct {
	w uintptr
	x *int
	z int
}

var g_nilptr *int = nil
type s_niluptr struct {
	w uintptr
	x unsafe.Pointer
	z int
}

var g_niluptr unsafe.Pointer = nil

func noescape(p unsafe.Pointer) unsafe.Pointer { x := uintptr(p); return unsafe.Pointer(x ^ 0) }
func num(p unsafe.Pointer) uintptr             { return uintptr(p) }
func ptrOf(x uintptr) unsafe.Pointer           { return unsafe.Pointer(x) }

var hide = noescape

type route struct {
	name string
	f    func(p unsafe.Pointer) unsafe.Pointer
}

var routes = []route{
	{"noescape", noescape},
	{"func value", func(p unsafe.Pointer) unsafe.Pointer { return hide(p) }},
	{"number", func(p unsafe.Pointer) unsafe.Pointer { x := num(p); return ptrOf(x) }},
	{"number gc", func(p unsafe.Pointer) unsafe.Pointer { x := num(p); runtime.GC(); return ptrOf(x) }},
}

var prefix string

var tally = map[string]int{}

func op(name string) string {
	for i := len(name) - 1; i > 0; i-- {
		if name[i] == ',' {
			return name[i+2:]
		}
	}
	return name
}

func report(name string, bad bool) {
	s := "right"
	if bad {
		s = "WRONG"
	}
	tally[prefix+", "+op(name)+": "+s]++
}

func try(name string, f func() bool) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 110 {
				s = s[:110]
			}
			tally[prefix+", "+op(name)+": PANIC "+s[:40]]++
		}
	}()
	report(name, !f())
}

// p is the address of the variable, q of another with the other value.
func forms(name string, p, q unsafe.Pointer) {
	for _, r := range routes {
		n := name + ", " + r.name
		first := *(*unsafe.Pointer)(p)
		other := *(*unsafe.Pointer)(q)
		same := func(w unsafe.Pointer) bool { return *(*unsafe.Pointer)(p) == w }
		try(n+", load", func() bool { return *(*unsafe.Pointer)(r.f(p)) == first })
		try(n+", atomic load", func() bool { return atomic.LoadPointer((*unsafe.Pointer)(r.f(p))) == first })
		try(n+", store", func() bool { *(*unsafe.Pointer)(r.f(p)) = other; return same(other) })
		try(n+", store back", func() bool { *(*unsafe.Pointer)(r.f(p)) = first; return same(first) })
		try(n+", atomic store", func() bool { atomic.StorePointer((*unsafe.Pointer)(r.f(p)), other); return same(other) })
		*(*unsafe.Pointer)(p) = first
		try(n+", store nil", func() bool { *(*unsafe.Pointer)(r.f(p)) = nil; return same(nil) })
		*(*unsafe.Pointer)(p) = first
		try(n+", swap", func() bool {
			return atomic.SwapPointer((*unsafe.Pointer)(r.f(p)), other) == first && same(other)
		})
		*(*unsafe.Pointer)(p) = first
		try(n+", swap nil", func() bool {
			return atomic.SwapPointer((*unsafe.Pointer)(r.f(p)), nil) == first && same(nil)
		})
		*(*unsafe.Pointer)(p) = first
		try(n+", cas", func() bool {
			return atomic.CompareAndSwapPointer((*unsafe.Pointer)(r.f(p)), first, other) && same(other)
		})
		*(*unsafe.Pointer)(p) = first
		if !same(first) {
			fmt.Println(n, "NOT RESTORED")
		}
	}
}

func group(name string, f func()) {
	if len(os.Args) > 1 && os.Args[1] != name {
		return
	}
	prefix = name
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 160 {
				s = s[:160]
			}
			tally["direct form PANIC"]++
			fmt.Println(name, "direct form PANIC", s)
		}
	}()
	f()
}

func main() {
	group("uptr", func() {
		var x unsafe.Pointer = unsafe.Pointer(&n1)
		var y unsafe.Pointer = unsafe.Pointer(&n2)
		forms("uptr local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_uptr{x: unsafe.Pointer(&n1)}
		forms("uptr field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []unsafe.Pointer{unsafe.Pointer(&n1), unsafe.Pointer(&n1), unsafe.Pointer(&n1)}
		forms("uptr element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("uptr element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]unsafe.Pointer
		arr[2] = unsafe.Pointer(&n1)
		forms("uptr array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("uptr global", unsafe.Pointer(&g_uptr), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("ptr", func() {
		var x *int = &n1
		var y *int = &n2
		forms("ptr local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_ptr{x: &n1}
		forms("ptr field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []*int{&n1, &n1, &n1}
		forms("ptr element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("ptr element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]*int
		arr[2] = &n1
		forms("ptr array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("ptr global", unsafe.Pointer(&g_ptr), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("map", func() {
		var x map[string]int = map[string]int{"a":1}
		var y map[string]int = map[string]int{"b":2}
		forms("map local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_map{x: map[string]int{"a":1}}
		forms("map field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []map[string]int{map[string]int{"a":1}, map[string]int{"a":1}, map[string]int{"a":1}}
		forms("map element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("map element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]map[string]int
		arr[2] = map[string]int{"a":1}
		forms("map array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("map global", unsafe.Pointer(&g_map), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("chan", func() {
		var x chan int = make(chan int,1)
		var y chan int = make(chan int,2)
		forms("chan local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_chan{x: make(chan int,1)}
		forms("chan field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []chan int{make(chan int,1), make(chan int,1), make(chan int,1)}
		forms("chan element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("chan element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]chan int
		arr[2] = make(chan int,1)
		forms("chan array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("chan global", unsafe.Pointer(&g_chan), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("func", func() {
		var x func() int = func() int { return n1 }
		var y func() int = func() int { return n2 }
		forms("func local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_func{x: func() int { return n1 }}
		forms("func field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []func() int{func() int { return n1 }, func() int { return n1 }, func() int { return n1 }}
		forms("func element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("func element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]func() int
		arr[2] = func() int { return n1 }
		forms("func array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("func global", unsafe.Pointer(&g_func), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("string", func() {
		var x string = str("one")
		var y string = str("two")
		forms("string local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_string{x: str("one")}
		forms("string field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []string{str("one"), str("one"), str("one")}
		forms("string element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("string element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]string
		arr[2] = str("one")
		forms("string array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("string global", unsafe.Pointer(&g_string), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("slice", func() {
		var x []int = []int{1}
		var y []int = []int{2}
		forms("slice local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_slice{x: []int{1}}
		forms("slice field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := [][]int{[]int{1}, []int{1}, []int{1}}
		forms("slice element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("slice element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3][]int
		arr[2] = []int{1}
		forms("slice array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("slice global", unsafe.Pointer(&g_slice), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("uintptr", func() {
		var x uintptr = 17
		var y uintptr = 18
		forms("uintptr local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_uintptr{x: 17}
		forms("uintptr field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []uintptr{17, 17, 17}
		forms("uintptr element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("uintptr element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]uintptr
		arr[2] = 17
		forms("uintptr array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("uintptr global", unsafe.Pointer(&g_uintptr), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("nilptr", func() {
		var x *int = nil
		var y *int = &n2
		forms("nilptr local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_nilptr{x: nil}
		forms("nilptr field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []*int{nil, nil, nil}
		forms("nilptr element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("nilptr element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]*int
		arr[2] = nil
		forms("nilptr array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("nilptr global", unsafe.Pointer(&g_nilptr), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	group("niluptr", func() {
		var x unsafe.Pointer = nil
		var y unsafe.Pointer = unsafe.Pointer(&n2)
		forms("niluptr local", unsafe.Pointer(&x), unsafe.Pointer(&y))
		s := &s_niluptr{x: nil}
		forms("niluptr field", unsafe.Pointer(&s.x), unsafe.Pointer(&y))
		e := []unsafe.Pointer{nil, nil, nil}
		forms("niluptr element", unsafe.Pointer(&e[1]), unsafe.Pointer(&y))
		forms("niluptr element 0", unsafe.Pointer(&e[0]), unsafe.Pointer(&y))
		var arr [3]unsafe.Pointer
		arr[2] = nil
		forms("niluptr array element", unsafe.Pointer(&arr[2]), unsafe.Pointer(&y))
		forms("niluptr global", unsafe.Pointer(&g_niluptr), unsafe.Pointer(&y))
		runtime.KeepAlive(s)
	})
	for _, k := range keys() {
		fmt.Println(tally[k], k)
	}
}

func keys() []string {
	var ks []string
	for k := range tally {
		i := 0
		for i < len(ks) && ks[i] < k {
			i++
		}
		ks = append(ks[:i], append([]string{k}, ks[i:]...)...)
	}
	return ks
}
