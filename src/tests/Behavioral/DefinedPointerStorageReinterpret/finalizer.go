package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
)

// A finalizer set through a defined pointer type keys on the POINTEE, as for any pointer: Go runs it only once the
// int the PT points at is unreachable. Here the ints stay reachable through cells while every PT is dropped, so no
// finalizer may run. Red at the base: the wrapper class answers itself as the referent, so the finalizer keys on
// the wrapper, which dies with the dropped PT.
var finalized atomic.Int32

func setThroughPT(c *int) {
	p := PT(c)
	runtime.SetFinalizer(p, func(PT) { finalized.Add(1) })
}

func churn() {
	for range 64 {
		_ = make([]byte, 1<<16)
	}
	runtime.GC()
}

func finalizerArm() {
	cells := make([]*int, 16)
	for i := range cells {
		cells[i] = new(int)
		*cells[i] = i
		setThroughPT(cells[i])
	}
	for range 3 {
		churn()
	}
	sum := 0
	for _, c := range cells {
		sum += *c
	}
	fmt.Println("finalized while the pointee lives", finalized.Load(), "sum", sum)
	runtime.KeepAlive(cells)
}
