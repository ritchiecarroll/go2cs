// The address of an array field, made a number, holds the array still for as long as the object lives. A finalizer, a cleanup and a
// weak pointer have to see the object's end all the same, and a slice of the array has to keep the object, number or not.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
	"weak"
)

type emb struct{ key [16]byte }

type inner struct {
	n   int
	buf [32]byte
}

type obj struct {
	name string
	buf  [64]byte
	in   inner
	rows [2][4]int32
	n    int
	emb
}

type block [64]byte

// A pointer to the array that only its slice made, in the object itself.
type self struct {
	name string
	buf  [64]byte
	q    *[64]byte
}

const count = 10

var (
	finalized atomic.Int64
	cleaned   atomic.Int64
	weaks     []func() bool
	numbers   []uintptr
	kept      [][]byte
	rowsKept  [][]int32
	back      []*obj
	junk      [][]byte
)

func state() string {
	dead := 0
	for _, isNil := range weaks {
		if isNil() {
			dead++
		}
	}
	return fmt.Sprint(finalized.Load(), " finalized, ", cleaned.Load(), " cleaned, ", dead, " weak pointers nil")
}

func collect(n int) {
	for i := 0; i < n; i++ {
		runtime.GC()
		time.Sleep(time.Millisecond)
	}
}

// Collects until the state is no longer what it was, and then a little more.
func settle(before string) string {
	for i := 0; i < 200 && state() == before; i++ {
		collect(1)
	}
	collect(4)
	return state()
}

type step struct {
	name string
	f    func(o *obj)
}

var addresses = []step{
	{"none", func(o *obj) {}},
	{"buf", func(o *obj) { numbers = append(numbers, uintptr(unsafe.Pointer(&o.buf))) }},
	{"three", func(o *obj) {
		numbers = append(numbers, uintptr(unsafe.Pointer(&o.in.buf)), uintptr(unsafe.Pointer(&o.key)), uintptr(unsafe.Pointer(&o.emb.key)),
			uintptr(unsafe.Pointer(&o.rows)), uintptr(unsafe.Pointer(&o.rows[1])), uintptr(unsafe.Pointer(&o.buf)))
	}},
	{"converted", func(o *obj) { (*[8]uint64)(unsafe.Pointer(&o.buf))[1] = 5 }},
}

var ends = []step{
	{"finalizer", func(o *obj) { runtime.SetFinalizer(o, func(*obj) { finalized.Add(1) }) }},
	{"cleanup", func(o *obj) { runtime.AddCleanup(o, func(int) { cleaned.Add(1) }, 1) }},
	{"both", func(o *obj) {
		runtime.SetFinalizer(o, func(*obj) { finalized.Add(1) })
		runtime.AddCleanup(o, func(int) { cleaned.Add(1) }, 1)
	}},
	{"weak", func(o *obj) {
		w, b, e := weak.Make(o), weak.Make(&o.buf), weak.Make(&o.buf[3])
		weaks = append(weaks, func() bool { return w.Value() == nil }, func() bool { return b.Value() == nil }, func() bool { return e.Value() == nil })
	}},
}

//go:noinline
func makeObjects(address, end step, addressFirst, slice bool) {
	for i := 0; i < count; i++ {
		o := &obj{name: "o"}
		if addressFirst {
			address.f(o)
		}
		end.f(o)
		if !addressFirst {
			address.f(o)
		}
		if slice {
			kept = append(kept, o.buf[2:9])
		}
	}
}

//go:noinline
func dropSlices() {
	n := 0
	for _, s := range kept {
		n += len(s)
	}
	kept = nil
	if n != 7*count {
		fmt.Println("slices", n)
	}
}

func reset() {
	finalized.Store(0)
	cleaned.Store(0)
	weaks, numbers = nil, nil
}

func objects() {
	for _, end := range ends {
		for _, address := range addresses {
			for _, first := range []bool{true, false} {
				reset()
				makeObjects(address, end, first, false)
				fmt.Println(end.name, address.name, first, "|", settle("0 finalized, 0 cleaned, 0 weak pointers nil"))
				reset()
				makeObjects(address, end, first, true)
				collect(4)
				held := state()
				dropSlices()
				fmt.Println(end.name, address.name, first, "|", held, "|", settle(held))
			}
		}
	}
}

func watch[T any](w weak.Pointer[T]) {
	weaks = append(weaks, func() bool { return w.Value() == nil })
}

// The rows of an array of arrays are one object with the struct around them, whichever is named first.
//
//go:noinline
func makeRows(rowFirst, addressFirst, sliceOfRow bool) {
	for i := 0; i < count; i++ {
		o := &obj{name: "r"}
		address := func() {
			numbers = append(numbers, uintptr(unsafe.Pointer(&o.rows[1])), uintptr(unsafe.Pointer(&o.buf)))
		}
		row := func() {
			watch(weak.Make(&o.rows[1]))
			runtime.AddCleanup(&o.rows[1], func(int) { cleaned.Add(1) }, 1)
		}
		if addressFirst {
			address()
		}
		if rowFirst {
			row()
		}
		watch(weak.Make(o))
		runtime.AddCleanup(o, func(int) { cleaned.Add(100) }, 1)
		if !rowFirst {
			row()
		}
		if !addressFirst {
			address()
		}
		if sliceOfRow {
			rowsKept = append(rowsKept, o.rows[1][1:3])
		} else {
			kept = append(kept, o.buf[2:9])
		}
	}
}

//go:noinline
func dropRows() {
	n := 0
	for _, s := range rowsKept {
		n += len(s)
	}
	rowsKept = nil
	if n != 2*count {
		fmt.Println("rows", n)
	}
}

func rows() {
	for i := 0; i < 8; i++ {
		reset()
		makeRows(i&1 != 0, i&2 != 0, i&4 != 0)
		collect(4)
		held := state()
		if i&4 != 0 {
			dropRows()
		} else {
			dropSlices()
		}
		fmt.Println("rows", i, "|", held, "|", settle(held))
	}
}

//go:noinline
func makeArrays() {
	for i := 0; i < count; i++ {
		a, b := new([64]byte), new(block)
		numbers = append(numbers, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)))
		runtime.SetFinalizer(a, func(*[64]byte) { finalized.Add(1) })
		runtime.SetFinalizer(b, func(*block) { finalized.Add(1) })
		w := weak.Make(new(block))
		c := new([64]byte)
		v := weak.Make(c)
		numbers = append(numbers, uintptr(unsafe.Pointer(c)))
		weaks = append(weaks, func() bool { return w.Value() == nil }, func() bool { return v.Value() == nil })
	}
}

//go:noinline
func makeSelves() {
	for i := 0; i < count; i++ {
		x := &self{name: "x"}
		x.q = (*[64]byte)(x.buf[:])
		numbers = append(numbers, uintptr(unsafe.Pointer(x.q)))
		runtime.SetFinalizer(x, func(*self) { finalized.Add(1) })
	}
}

//go:noinline
func number(o *obj) uintptr { return uintptr(unsafe.Pointer(&o.buf)) }

// The object that only a slice keeps: its weak pointers find it at any time, and it can give the number again.
//
//go:noinline
func sliced() ([]byte, weak.Pointer[obj], weak.Pointer[[64]byte]) {
	o := &obj{name: "s", n: 7}
	o.buf[5] = 9
	number(o)
	return o.buf[:], weak.Make(o), weak.Make(&o.buf)
}

//go:noinline
func look(w weak.Pointer[obj], b weak.Pointer[[64]byte]) string {
	o, p := w.Value(), b.Value()
	if o == nil || p == nil {
		return fmt.Sprint(o == nil, p == nil)
	}
	number(o)
	o.n++
	return fmt.Sprint(o.name, o.n, o.buf[5], p == &o.buf, w == weak.Make(o), b == weak.Make(&o.buf))
}

//go:noinline
func looks() (weak.Pointer[obj], weak.Pointer[[64]byte]) {
	s, w, b := sliced()
	for i := 0; i < 5; i++ {
		runtime.GC()
		fmt.Println(look(w, b), s[5])
	}
	return w, b
}

//go:noinline
func steady(w weak.Pointer[obj], b weak.Pointer[[64]byte]) bool {
	o := w.Value()
	if o == nil || b.Value() == nil {
		return false
	}
	n := number(o)
	j := make([]byte, 100)
	runtime.Gosched()
	same := n == number(o) && *(*byte)(unsafe.Add(unsafe.Pointer(&o.buf), 5)) == 9
	runtime.KeepAlive(o)
	runtime.KeepAlive(j)
	return same
}

//go:noinline
func busy() {
	var group sync.WaitGroup
	var wrong atomic.Int64
	stop := make(chan bool)
	s, w, b := sliced()
	for g := 0; g < 3; g++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if !steady(w, b) {
					wrong.Add(1)
				}
			}
		}()
	}
	for i := 0; i < 50; i++ {
		runtime.GC()
	}
	close(stop)
	group.Wait()
	fmt.Println("read while collecting:", wrong.Load(), "wrong", s[5])
}

// A finalizer that brings the object back and sets itself again.
func again(o *obj) {
	if finalized.Add(1) >= 5 {
		return
	}
	number(o)
	runtime.SetFinalizer(o, again)
}

//go:noinline
func makeAgain() weak.Pointer[obj] {
	o := &obj{name: "again"}
	number(o)
	runtime.SetFinalizer(o, again)
	return weak.Make(o)
}

//go:noinline
func makeBack() weak.Pointer[obj] {
	o := &obj{name: "back"}
	number(o)
	runtime.SetFinalizer(o, func(o *obj) { back = append(back, o); finalized.Add(1) })
	return weak.Make(o)
}

//go:noinline
func takeBack(old weak.Pointer[obj]) ([]byte, weak.Pointer[obj]) {
	o := back[0]
	back = nil
	number(o)
	w := weak.Make(o)
	fmt.Println("a new weak pointer:", w.Value() == o, w == old, w == weak.Make(o))
	return o.buf[:], w
}

//go:noinline
func heldAgain(old weak.Pointer[obj]) weak.Pointer[obj] {
	s, w := takeBack(old)
	collect(4)
	fmt.Println("held by a slice:", w.Value() != nil, old.Value() == nil, s[5])
	return w
}

// A pointer to the array alone outlives every other pointer to the object, and its number stays.
//
//go:noinline
func makeView() (*[64]byte, uintptr) {
	o := &obj{name: "v"}
	runtime.SetFinalizer(o, func(*obj) { finalized.Add(1) })
	number(o)
	q := (*[64]byte)(o.buf[:])
	return q, uintptr(unsafe.Pointer(q))
}

//go:noinline
func view() {
	q, n := makeView()
	collect(3)
	for i := 0; i < 1000; i++ {
		junk = append(junk, make([]byte, 64))
	}
	collect(3)
	fmt.Println("a pointer to the array:", n == uintptr(unsafe.Pointer(q)), finalized.Load())
	runtime.KeepAlive(q)
}

func main() {
	objects()
	rows()

	const none = "0 finalized, 0 cleaned, 0 weak pointers nil"
	reset()
	makeArrays()
	fmt.Println("arrays |", settle(none))
	reset()
	makeSelves()
	fmt.Println("a pointer in the object |", settle(none))

	w, b := looks()
	collect(4)
	fmt.Println(look(w, b))
	busy()

	reset()
	wa := makeAgain()
	for i := 0; i < 500 && finalized.Load() < 5; i++ {
		collect(1)
	}
	collect(4)
	fmt.Println("set again:", finalized.Load(), wa.Value() == nil)

	reset()
	wb := makeBack()
	fmt.Println("brought back |", settle(none), "|", len(back), wb.Value() == nil)
	w = heldAgain(wb)
	collect(4)
	fmt.Println("gone:", w.Value() == nil)

	reset()
	view()
	fmt.Println("no pointer |", settle(none))
}
