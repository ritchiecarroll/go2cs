package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

// A DEFINED type over a Go pointer (`type intptr *int`) converts to a defined type over unsafe.Pointer just as
// *int does, since Go converts through the operand's underlying pointer type (P3's #3 seat read, NOTE1).
type intptr *int

type intptrptr *intptr

type cellptr *cell

// finalizedBy counts, per spelling, the finalizers that ran on cells a minted pointer still reaches. Go never runs
// one while the pointer is live.
var finalizedBy [4]atomic.Int32

// mintCellptr returns the only reference to a fresh cell, as a defined pointer type, with a finalizer on the cell.
// The cell's n names its spelling: n/100.
func mintCellptr(n int) cellptr {
	c := &cell{n: n}
	runtime.SetFinalizer(c, func(c *cell) { finalizedBy[c.n/100].Add(1) })
	return c
}

func namedPtrArm() {
	n := 7
	p := stringptr(intptr(&n))
	fmt.Println("named ptr", *(*int)(p))

	var ip intptr = &n
	q := stringptr(ip)
	*(*int)(q) = 11
	fmt.Println("named var write", n, *ip)

	pp := stringptr(intptrptr(&ip))
	fmt.Println("named ptr to ptr", **(*intptr)(pp))

	c := cell{n: 9}
	r := stringptr(cellptr(&c))
	churn()
	fmt.Println("named struct ptr after churn", (*cell)(r).n)

	var nilp intptr
	fmt.Println("named nil", stringptr(nilp) == nil)

	fmt.Println("named same address", uintptr(stringptr(ip)) == uintptr(stringptr(&n)), uintptr(unsafe.Pointer(ip)) == uintptr(unsafe.Pointer(&n)))

	// Retention: each pointer below is the only reference to its cell, converted from a defined pointer type to the
	// defined type over unsafe.Pointer, to unsafe.Pointer, to its alias, and through unsafe.Pointer to the defined type.
	viaNamed, viaUnsafe := make([]stringptr, 16), make([]unsafe.Pointer, 16)
	viaAlias, viaBoth := make([]ptr, 16), make([]stringptr, 16)
	for i := range 16 {
		viaNamed[i] = stringptr(mintCellptr(i))
		viaUnsafe[i] = unsafe.Pointer(mintCellptr(100 + i))
		viaAlias[i] = ptr(mintCellptr(200 + i))
		viaBoth[i] = stringptr(unsafe.Pointer(mintCellptr(300 + i)))
	}
	for range 3 {
		churn()
	}
	fmt.Println("named finalized", finalizedBy[0].Load(), finalizedBy[1].Load(), finalizedBy[2].Load(), finalizedBy[3].Load())
	sum := 0
	for i := range 16 {
		sum += (*cell)(viaNamed[i]).n + (*cell)(viaUnsafe[i]).n + (*cell)(viaAlias[i]).n + (*cell)(unsafe.Pointer(viaBoth[i])).n
	}
	fmt.Println("named retained", sum)
	runtime.KeepAlive(viaNamed)
	runtime.KeepAlive(viaUnsafe)
	runtime.KeepAlive(viaAlias)
	runtime.KeepAlive(viaBoth)
}
