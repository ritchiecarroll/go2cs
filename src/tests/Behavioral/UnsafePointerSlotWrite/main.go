package main

// A write through (*unsafe.Pointer)(unsafe.Pointer(slot)), where slot is the address of a typed-pointer variable, lands
// in that variable: a plain store, atomic.StorePointer, SwapPointer and CompareAndSwapPointer, with the slot spelled
// as &x.field and as a **T parameter (protobuf's protolazy and presence helpers write it the second way). LoadPointer
// is the control on both spellings. The same writes run under defer and go, whose arguments Go evaluates at the
// statement, and in a for loop's post statement; CompareAndSwapPointer compares pointers as Go does, so two spellings
// of one address are equal.

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type node struct {
	id   int
	next *int
}

func storeP(p **int, v *int) {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(v))
}

func loadP(p **int) *int {
	return (*int)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(p))))
}

func swapP(p **int, v *int) *int {
	return (*int)(atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(v)))
}

func casP(p **int, old, v *int) bool {
	return atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(old), unsafe.Pointer(v))
}

func casNilP(p **int, v *int) bool {
	return atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(p)), nil, unsafe.Pointer(v))
}

func plainP(p **int, v *int) {
	*(*unsafe.Pointer)(unsafe.Pointer(p)) = unsafe.Pointer(v)
}

func plainNilP(p **int) {
	*(*unsafe.Pointer)(unsafe.Pointer(p)) = unsafe.Pointer(nil)
}

func storeNilP(p **int) {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(nil))
}

func deferStore(v *int) (ip *int) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), unsafe.Pointer(v))
	return nil
}

func deferSwap(v *int) (ip *int) {
	defer atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), unsafe.Pointer(v))
	return nil
}

func deferCAS(v *int) (ip *int) {
	defer atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), nil, unsafe.Pointer(v))
	return nil
}

func deferStoreP(p **int, v *int) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(v))
}

func deferStoreField(n *node, v *int) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&n.next)), unsafe.Pointer(v))
}

// The value is evaluated at the defer statement: the later assignment to v does not reach the slot.
func deferStoreEager(v, later *int) (ip *int) {
	defer atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&ip)), unsafe.Pointer(v))
	v = later
	return nil
}

func waitFor(p **int) *int {
	for {
		if got := (*int)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(p)))); got != nil {
			return got
		}

		runtime.Gosched()
	}
}

func goStoreP(p **int, v *int) {
	go atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(p)), unsafe.Pointer(v))
}

func goCASP(p **int, v *int) {
	go atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(p)), nil, unsafe.Pointer(v))
}

func forPost(v *int) *int {
	var ip *int

	for i := 0; i < 1; *(*unsafe.Pointer)(unsafe.Pointer(&ip)) = unsafe.Pointer(v) {
		i++
	}

	return ip
}

func forPostP(p **int, v *int) {
	for i := 0; i < 1; *(*unsafe.Pointer)(unsafe.Pointer(p)) = unsafe.Pointer(v) {
		i++
	}
}

func main() {
	x, y := 1, 2

	// The slot spelled &x.field.
	n := &node{id: 1}
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&n.next)), unsafe.Pointer(&x))
	fmt.Println("field StorePointer:", n.next == &x)
	fmt.Println("field LoadPointer:", (*int)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&n.next)))) == &x)
	old := (*int)(atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(&n.next)), unsafe.Pointer(&y)))
	fmt.Println("field SwapPointer:", old == &x, n.next == &y)
	ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&n.next)), unsafe.Pointer(&y), unsafe.Pointer(&x))
	fmt.Println("field CompareAndSwapPointer:", ok, n.next == &x)
	ok = atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(&n.next)), unsafe.Pointer(&y), unsafe.Pointer(&y))
	fmt.Println("field CompareAndSwapPointer, stale old:", ok, n.next == &x)
	*(*unsafe.Pointer)(unsafe.Pointer(&n.next)) = unsafe.Pointer(&y)
	fmt.Println("field plain store:", n.next == &y)
	*(*unsafe.Pointer)(unsafe.Pointer(&n.next)) = nil
	fmt.Println("field plain store nil:", n.next == nil)

	// The slot spelled as a **T parameter.
	m := &node{id: 2}
	storeP(&m.next, &x)
	fmt.Println("param StorePointer:", m.next == &x)
	loaded := &node{id: 3, next: &x}
	fmt.Println("param LoadPointer:", loadP(&loaded.next) == &x)
	old = swapP(&m.next, &y)
	fmt.Println("param SwapPointer:", old == &x, m.next == &y)
	fmt.Println("param CompareAndSwapPointer:", casP(&m.next, &y, &x), m.next == &x)
	fmt.Println("param CompareAndSwapPointer, stale old:", casP(&m.next, &y, &y), m.next == &x)
	plainP(&m.next, &y)
	fmt.Println("param plain store:", m.next == &y)
	m.next = nil
	fmt.Println("param CompareAndSwapPointer from nil:", casNilP(&m.next, &x), m.next == &x)
	fmt.Println("param CompareAndSwapPointer from nil, taken:", casNilP(&m.next, &y), m.next == &x)

	// A typed-pointer local.
	var ip *int
	*(*unsafe.Pointer)(unsafe.Pointer(&ip)) = unsafe.Pointer(&x)
	fmt.Println("local plain store:", ip == &x)

	// Slots holding nil before the write: a local's own box.
	var lp *int
	fmt.Println("local LoadPointer nil:", atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&lp))) == nil)
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&lp)), unsafe.Pointer(&x))
	fmt.Println("local StorePointer:", lp == &x)
	var sp *int
	fmt.Println("local SwapPointer from nil:", swapP(&sp, &y) == nil, sp == &y)
	var cp *int
	fmt.Println("local CompareAndSwapPointer from nil:", casNilP(&cp, &x), cp == &x)
	var pp *int
	storeP(&pp, &y)
	fmt.Println("local StorePointer through a parameter:", pp == &y, loadP(&pp) == &y)

	// unsafe.Pointer(nil) is nil, through a parameter as through a local.
	np := &x
	plainNilP(&np)
	fmt.Println("param plain store unsafe.Pointer(nil):", np == nil)
	np = &x
	storeNilP(&np)
	fmt.Println("param StorePointer unsafe.Pointer(nil):", np == nil)

	// The statement forms.
	fmt.Println("defer StorePointer:", deferStore(&x) == &x)
	fmt.Println("defer SwapPointer:", deferSwap(&y) == &y)
	fmt.Println("defer CompareAndSwapPointer:", deferCAS(&x) == &x)
	var dp *int
	deferStoreP(&dp, &y)
	fmt.Println("defer StorePointer through a parameter:", dp == &y)
	dn := &node{id: 4}
	deferStoreField(dn, &x)
	fmt.Println("defer StorePointer, field:", dn.next == &x)
	fmt.Println("defer StorePointer, value evaluated at the statement:", deferStoreEager(&x, &y) == &x)
	var gp *int
	goStoreP(&gp, &x)
	fmt.Println("go StorePointer:", waitFor(&gp) == &x)
	var gc *int
	goCASP(&gc, &y)
	fmt.Println("go CompareAndSwapPointer:", waitFor(&gc) == &y)
	fmt.Println("for post plain store:", forPost(&x) == &x)
	var fp *int
	forPostP(&fp, &y)
	fmt.Println("for post plain store through a parameter:", fp == &y)

	// Pointer equality: &arr[1] spelled twice is one address.
	var arr [3]int
	var ep *int
	storeP(&ep, &arr[1])
	fmt.Println("CompareAndSwapPointer, one address spelled twice:", casP(&ep, &arr[1], &arr[2]), ep == &arr[2])
	fmt.Println("CompareAndSwapPointer, another address:", casP(&ep, &arr[1], &arr[0]), ep == &arr[2])
}
