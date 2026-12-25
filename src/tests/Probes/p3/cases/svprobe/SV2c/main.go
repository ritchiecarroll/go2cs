package main

import (
	"fmt"
	"os"
	"sync"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func d1(a *[25]uint64) { a[0] += 1 }

func g1(a *[25]uint64, wg *sync.WaitGroup) { a[1] += 2; wg.Done() }

func main() {
	var m [25]uint64
	func() {
		a := &m
		if len(os.Args) > 5 {
			d := new(state)
			a = (*[25]uint64)(unsafe.Pointer(&d.a))
		}
		defer d1(a)
		var wg sync.WaitGroup
		wg.Add(1)
		go g1(a, &wg)
		wg.Wait()
	}()
	fmt.Println(m[0], m[1])
}
