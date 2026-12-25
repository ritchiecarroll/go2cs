package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
)

type DLL struct{ n int }

// x/sys/windows LazyDLL's shape: an atomic load and store of a pointer FIELD through (*unsafe.Pointer)(unsafe.Pointer(&d.dll)).
type Lazy struct {
	mu  sync.Mutex
	dll *DLL
}

var loads int

func (d *Lazy) Load() {
	if atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&d.dll))) != nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.dll != nil {
		return
	}
	loads++
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&d.dll)), unsafe.Pointer(&DLL{n: loads}))
}

// bytedance/gopkg lscq's shape: CAS on a pointer field.
type node struct{ v int }
type queue struct{ head *node }

func main() {
	d := &Lazy{}
	d.Load()
	d.Load()
	d.Load()
	fmt.Println("lazy loads:", loads, d.dll != nil)

	q := &queue{head: &node{v: 1}}
	old := unsafe.Pointer(q.head)
	ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&q.head)), old, unsafe.Pointer(&node{v: 2}))
	fmt.Println("cas field:", ok, q.head.v)

	prev := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&q.head)), unsafe.Pointer(&node{v: 3}))
	fmt.Println("swap field:", (*node)(prev).v, q.head.v)

	var local *node
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&local)), unsafe.Pointer(&node{v: 4}))
	fmt.Println("store local:", local != nil)
}
