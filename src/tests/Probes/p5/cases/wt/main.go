package main

import (
	"fmt"
	"os"
	"sync"
	"unsafe"
)

func word(p uintptr) uintptr { return *(*uintptr)(unsafe.Pointer(p)) }

func wordP(p uintptr) uintptr { return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(p))) }

var keep [64]*uintptr

func run(name string, threads, rounds int, body func(g, i int, a []uintptr) (uintptr, uintptr)) {
	var wg sync.WaitGroup
	bad := make([]int, threads)
	ref := make([]int, threads)
	for g := range threads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := make([]uintptr, 64)
			for i := range rounds {
				func() {
					defer func() {
						if e := recover(); e != nil {
							if ref[g] == 0 {
								println(name, "refused", g, i, fmt.Sprint(e))
							}
							ref[g]++
						}
					}()
					got, want := body(g, i, a)
					if got != want {
						if bad[g] < 3 {
							println(name, "wrong", g, i, "got", got, "want", want, "word now", a[i&63])
						}
						bad[g]++
					}
				}()
			}
		}()
	}
	wg.Wait()
	b, r := 0, 0
	for g := range threads {
		b += bad[g]
		r += ref[g]
	}
	fmt.Println(name, "wrong", b, "refused", r)
}

func main() {
	only := ""
	if len(os.Args) > 1 {
		only = os.Args[1]
	}
	one := func(name string, threads int, body func(g, i int, a []uintptr) (uintptr, uintptr)) {
		if only == "" || only == name {
			run(name, threads, 100000, body)
		}
	}
	plain := func(g, i int, a []uintptr) (uintptr, uintptr) {
		a[i&63] = uintptr(i)
		return word(uintptr(unsafe.Pointer(&a[i&63]))), uintptr(i)
	}
	one("one", 1, plain)
	one("eight", 8, plain)
	one("pointer", 8, func(g, i int, a []uintptr) (uintptr, uintptr) {
		a[i&63] = uintptr(i)
		return wordP(uintptr(unsafe.Pointer(&a[i&63]))), uintptr(i)
	})
	one("mixed", 8, func(g, i int, a []uintptr) (uintptr, uintptr) {
		a[i&63] = uintptr(i)
		v := wordP(uintptr(unsafe.Pointer(&a[i&63])))
		p := new(unsafe.Pointer)
		u := uintptr(unsafe.Pointer(p))
		_ = u
		return v, uintptr(i)
	})
	one("stored", 8, func(g, i int, a []uintptr) (uintptr, uintptr) {
		p := &a[i&63]
		*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(p)))) = uintptr(i)
		return a[i&63], uintptr(i)
	})
	one("variable", 8, func(g, i int, a []uintptr) (uintptr, uintptr) {
		p := new(uintptr)
		*p = uintptr(i)
		return word(uintptr(unsafe.Pointer(p))), *p
	})
}
