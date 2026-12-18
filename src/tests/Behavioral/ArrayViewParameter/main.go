package main

import (
	"fmt"
	"sync"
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

// rstate holds a reference beside a [200]byte field. The field is an array with storage of its own, so the view over
// it is a native window like state's; rs below is the struct whose field's bytes live inside the struct.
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

// words is a field whose bytes are inside the struct, and rs holds a reference beside it: a view of that field reads
// and writes the field's live bytes at every access (the reinterpreted kind, design section 19).
type words struct{ a, b, c, d uint64 }

type rs struct {
	w    words
	name string
}

// probe4 indexes, ranges both ways, loads, stores, and reads past the end under recover.
func probe4(a *[4]uint64, past int) (s uint64, msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	a[1] += 5
	(*a)[2] = a[1] * 2
	for i, x := range a {
		s += uint64(i) * x
	}
	for _, x := range *a {
		s += x
	}
	v := *a
	v[3] = 9
	*a = v
	s += a[past]
	return s, msg
}

// deferred and spawned receive the pointer at a defer and a go site.
func deferred(a *[25]uint64) {
	a[0] += 100
}

func spawned(a *[25]uint64, wg *sync.WaitGroup) {
	a[1] += 200
	wg.Done()
}

// shared is a package variable a view is stored in before a call passes it.
var shared *[25]uint64

func global(a *[25]uint64) uint64 {
	a[2] = 300
	return a[2] + a[24]
}

func sites(d *state, m *[25]uint64, useView bool) {
	a := m
	if useView {
		a = (*[25]uint64)(unsafe.Pointer(&d.a))
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go spawned(a, &wg)
	wg.Wait()
	defer deferred(a)
	defer deferred((*[25]uint64)(unsafe.Pointer(&d.a)))
	shared = m
	if useView {
		shared = (*[25]uint64)(unsafe.Pointer(&d.a))
	}
	fmt.Println(global(shared))
}

// deref indexes the pointer's dereference.
func deref(a *[25]uint64) uint64 {
	(*a)[5] = 5
	return (*a)[5] + (*a)[6]
}

// first is generic; pair and second take explicit type arguments.
func first[T any](a *[25]uint64, t T) uint64 {
	return a[0]
}

func pair[T, U any](a *[25]uint64, t T, u U) uint64 {
	return a[1] + a[0]
}

// two is a method reached through a method expression.
func (d *state) two(a *[25]uint64, m *[25]uint64) uint64 {
	return a[24] + m[24]
}

// box is a generic type whose method takes the pointer.
type box[T any] struct{ t T }

func (b *box[T]) third(a *[25]uint64) uint64 {
	return a[3]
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

	// The reinterpreted kind: a view of a field whose bytes are inside a struct that holds a reference.
	q := &rs{w: words{1, 2, 3, 4}, name: "q"}
	fmt.Println(probe4((*[4]uint64)(unsafe.Pointer(&q.w)), 3))
	fmt.Println(probe4((*[4]uint64)(unsafe.Pointer(&q.w)), 4))
	fmt.Println(q.w, q.name)

	// A defer and a go site, and a package variable, each passing a view or an ordinary array.
	var o [25]uint64
	sites(d, &o, true)
	sites(d, &o, false)
	fmt.Println(d.a[0], d.a[8], d.a[16], d.a[199], o[0], o[1], o[2])

	// The carriers: a copy of a carrier and a var declaration.
	c := (*[25]uint64)(unsafe.Pointer(&d.a))
	c2 := c
	var c3 = c2
	fmt.Println(deref(c2), deref(c3), first(c3, "s"), pair[int, string](c2, 1, "s"))
	fmt.Println((*state).two(d, c, &o), (&box[int]{}).third(c3))

	// The control: an ordinary array through the same functions.
	var m [25]uint64
	twice(&m)
	fmt.Println(m[0], m[24], sum(&m))
	fmt.Println(copyRange(&m), liveRange(&m), window(&m), m[3])

	// A conversion written in the defer call itself, its callee reached no other way.
	siteConv(d)
	fmt.Println(d.a[0], d.a[1])
}

// deferredConv is reached only by the conversion written in siteConv's defer call.
func deferredConv(a *[25]uint64) {
	a[0] += 200
}

func siteConv(d *state) {
	defer deferredConv((*[25]uint64)(unsafe.Pointer(&d.a)))
}
