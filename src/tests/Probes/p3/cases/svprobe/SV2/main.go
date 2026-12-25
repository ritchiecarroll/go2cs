package main

import (
	"fmt"
	"sync"
	"unsafe"
)

type state struct {
	a [200]byte
	n int
}

func d1(a *[25]uint64) { a[0] += 1 }

func g1(a *[25]uint64, wg *sync.WaitGroup) { a[1] += 2; wg.Done() }

func p1(a *[25]uint64) { a[2] += 3 }

func o1(a *[25]uint64) { a[3] += 4 }

func d2(a *[25]uint64) { a[4] += 5 }

func run(d *state) {
	a := (*[25]uint64)(unsafe.Pointer(&d.a))
	defer d1(a)
	var wg sync.WaitGroup
	wg.Add(1)
	go g1(a, &wg)
	wg.Wait()
	p1(a)
	defer p1(a)
	wg.Add(1)
	go func() { p1(a); wg.Done() }()
	wg.Wait()
	var c *[25]uint64
	if d.n != 0 {
		c = new([25]uint64)
	} else {
		c = (*[25]uint64)(unsafe.Pointer(&d.a))
	}
	defer d2(c)
}

func main() {
	d := new(state)
	run(d)
	fmt.Println(d.a[0], d.a[8], d.a[16], d.a[24], d.a[32])
	var m [25]uint64
	func() { defer d1(&m); defer o1(&m); o1(&m); p1(&m); defer d2(&m) }()
	var wg sync.WaitGroup
	wg.Add(1)
	go g1(&m, &wg)
	wg.Wait()
	fmt.Println(m[0], m[1], m[2], m[3], m[4])
}
