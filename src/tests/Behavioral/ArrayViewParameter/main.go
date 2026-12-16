package main

import (
	"fmt"
	"unsafe"
)

// x/crypto/sha3's permute keeps a pointer that is either a fresh array or a view of a struct's bytes
// as a *[25]uint64, then hands it to a function that indexes it. The view has no array of its own, so
// every parameter it reaches reads and writes its elements in place, as Go's pointer does.
type state struct {
	a [200]byte
	n int
}

// mix reads and writes every element.
func mix(a *[25]uint64) {
	for i := range a {
		a[i] = a[i]*31 + uint64(i)
	}
}

// twice passes the pointer on.
func twice(a *[25]uint64) {
	mix(a)
	mix(a)
}

// sum ranges over the values.
func sum(a *[25]uint64) uint64 {
	var s uint64
	for _, x := range a {
		s += x
	}
	return s
}

// reset stores a whole array through the pointer.
func reset(a *[25]uint64, v [25]uint64) {
	*a = v
}

// copyRange ranges the array a dereference copies once: the writes in the loop do not reach x.
func copyRange(a *[25]uint64) uint64 {
	var s uint64
	for i, x := range *a {
		if i+1 < len(a) {
			a[i+1] += x
		}
		s += x
	}
	return s
}

// liveRange ranges the pointer, which reads each element when its round comes: x sees the earlier writes.
func liveRange(a *[25]uint64) uint64 {
	var s uint64
	for i, x := range a {
		if i+1 < len(a) {
			a[i+1] += x
		}
		s += x
	}
	return s
}

// window slices the array and takes an element's address.
func window(a *[25]uint64) []uint64 {
	p := &a[3]
	*p = 42
	return a[2:5]
}

// isNil compares the pointer with nil.
func isNil(a *[25]uint64) bool {
	return a == nil
}

// rstate holds a reference, so it has no address to view: the view of its bytes is read again at every access.
type rstate struct {
	a    [200]byte
	name string
}

func (r *rstate) run() {
	a := (*[25]uint64)(unsafe.Pointer(&r.a))
	twice(a)
	fmt.Println(r.name, r.a[0], r.a[8], r.a[199], sum(a))
	fmt.Println(copyRange(a), liveRange(a), r.snapshot(a)[24])
	var v [25]uint64
	v[3] = 7
	reset(a, v)
	fmt.Println(r.a[24], r.a[25], sum(a), isNil(a))
}

func (r *rstate) snapshot(a *[25]uint64) [25]uint64 {
	return *a
}

func (d *state) permute() {
	var a *[25]uint64
	if uintptr(unsafe.Pointer(&d.a))%8 != 0 {
		a = new([25]uint64)
	} else {
		a = (*[25]uint64)(unsafe.Pointer(&d.a))
	}
	twice(a)
	d.n++
}

func (d *state) direct() uint64 {
	return sum((*[25]uint64)(unsafe.Pointer(&d.a)))
}

// snapshot is a method callee that loads the whole array.
func (d *state) snapshot(a *[25]uint64) [25]uint64 {
	return *a
}

func main() {
	d := new(state)
	for i := range d.a {
		d.a[i] = byte(i)
	}
	d.permute()
	fmt.Println(d.a[0], d.a[7], d.a[8], d.a[199], d.n)
	fmt.Println(d.direct())

	s := d.snapshot((*[25]uint64)(unsafe.Pointer(&d.a)))
	fmt.Println(s[0], s[24])

	var v [25]uint64
	v[0], v[24] = 1, 2
	reset((*[25]uint64)(unsafe.Pointer(&d.a)), v)
	fmt.Println(d.a[0], d.a[8], d.a[192], d.a[199])

	fmt.Println(copyRange((*[25]uint64)(unsafe.Pointer(&d.a))), liveRange((*[25]uint64)(unsafe.Pointer(&d.a))))
	w := window((*[25]uint64)(unsafe.Pointer(&d.a)))
	fmt.Println(w, d.a[24], isNil((*[25]uint64)(unsafe.Pointer(&d.a))), isNil(nil))

	r := &rstate{name: "r"}
	for i := range r.a {
		r.a[i] = byte(i * 3)
	}
	r.run()

	// The control: an ordinary array through the same functions.
	var m [25]uint64
	twice(&m)
	fmt.Println(m[0], m[24], sum(&m))
	fmt.Println(copyRange(&m), liveRange(&m), window(&m), m[3])
}
