// The price of taking a pointer and its number from new variables, PW_N times each (10,000,000): the allocation alone,
// unsafe.Pointer(x), uintptr(unsafe.Pointer(x)), the number of a field's address, and noescape. Prints ns an operation;
// the memory is read from outside. The numbers differ from run to run, so this program is not compared line for line.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
	"unsafe"
)

type node struct {
	n    int64
	up   unsafe.Pointer
	next *node
}

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

var keep *node
var sum uintptr
var last unsafe.Pointer

func timeIt(name string, n int, f func(n int)) {
	t := time.Now()
	f(n)
	d := time.Since(t)
	fmt.Printf("%-46s %8.1f ns/op\n", name, float64(d.Nanoseconds())/float64(n))
}

func main() {
	n := 10_000_000
	if v, err := strconv.Atoi(os.Getenv("PW_N")); err == nil {
		n = v
	}
	timeIt("new(node) alone", n, func(n int) {
		for i := 0; i < n; i++ {
			x := &node{n: int64(i)}
			keep = x
		}
	})
	timeIt("unsafe.Pointer(x)", n, func(n int) {
		for i := 0; i < n; i++ {
			x := &node{n: int64(i)}
			last = unsafe.Pointer(x)
		}
	})
	timeIt("uintptr(unsafe.Pointer(x))", n, func(n int) {
		for i := 0; i < n; i++ {
			x := &node{n: int64(i)}
			keep = x
			sum += uintptr(unsafe.Pointer(x)) & 1
		}
	})
	timeIt("uintptr(unsafe.Pointer(&x.up))", n, func(n int) {
		for i := 0; i < n; i++ {
			x := &node{n: int64(i)}
			keep = x
			sum += uintptr(unsafe.Pointer(&x.up)) & 1
		}
	})
	timeIt("noescape(unsafe.Pointer(&x.up))", n, func(n int) {
		for i := 0; i < n; i++ {
			x := &node{n: int64(i)}
			last = noescape(unsafe.Pointer(&x.up))
		}
	})
	timeIt("uintptr of one variable's address, again", n, func(n int) {
		x := &node{n: 1}
		keep = x
		for i := 0; i < n; i++ {
			sum += uintptr(unsafe.Pointer(&x.up)) & 1
		}
	})
	timeIt("load through (*unsafe.Pointer)(unsafe.Pointer(&x.up))", n, func(n int) {
		v := int64(3)
		x := &node{n: 1, up: unsafe.Pointer(&v)}
		keep = x
		for i := 0; i < n; i++ {
			sum += uintptr(*(*int64)(*(*unsafe.Pointer)(unsafe.Pointer(&x.up)))) & 1
		}
	})
	fmt.Println("done", sum&0)
}
