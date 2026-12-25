package main

import (
	"fmt"
	"os"
	"sync"
	"unsafe"
)

func word(p uintptr) T { return *(*T)(unsafe.Pointer(p)) }


type T = int

func run(name string, threads, rounds int, body func(g, i int, a []T) (T, T)) {
	var wg sync.WaitGroup
	bad := make([]int, threads)
	ref := make([]int, threads)
	for g := range threads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := make([]T, 64)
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
	one := func(name string, threads int, body func(g, i int, a []T) (T, T)) {
		if only == "" || only == name {
			run(name, threads, 100000, body)
		}
	}
	plain := func(g, i int, a []T) (T, T) {
		a[i&63] = T(i)
		return word(uintptr(unsafe.Pointer(&a[i&63]))), T(i)
	}
	one("one", 1, plain)
	one("eight", 8, plain)
	one("stored", 8, func(g, i int, a []T) (T, T) {
		p := &a[i&63]
		*(*T)(unsafe.Pointer(uintptr(unsafe.Pointer(p)))) = T(i)
		return a[i&63], T(i)
	})
	one("variable", 8, func(g, i int, a []T) (T, T) {
		p := new(T)
		*p = T(i)
		return word(uintptr(unsafe.Pointer(p))), *p
	})
}
