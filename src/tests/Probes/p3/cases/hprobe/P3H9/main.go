package main

// Tries to break the hold that keeps a number header's source alive until the header that receives the number is
// complete. In Go every line reads 0: the two variables name one array.

import (
	"fmt"
	"reflect"
	"runtime"
	"sync/atomic"
	"unsafe"
)

func sh(p *[]byte) *reflect.SliceHeader { return (*reflect.SliceHeader)(unsafe.Pointer(p)) }

var others [4][]byte

func same(b, data []byte) bool { return len(b) == len(data) && len(b) > 0 && &b[0] == &data[0] }

func fresh(i int) []byte {
	data := make([]byte, 24+i%8)
	data[0] = byte(i)
	return data
}

func collect(gc bool) {
	if gc {
		runtime.GC()
	}
}

// The number waits in a local while four other headers are read.
func fifth(i int, gc bool) bool {
	data := fresh(i)
	var b []byte
	d := sh(&data).Data
	n := 0
	for j := range others {
		n += sh(&others[j]).Len
	}
	collect(gc)
	bh := sh(&b)
	bh.Data = d
	bh.Len = len(data)
	bh.Cap = len(data)
	return n == 32 && same(b, data)
}

// The number waits while four whole headers are copied, each complete.
func fifthCopies(i int, gc bool) bool {
	data := fresh(i)
	var b []byte
	d := sh(&data).Data
	for j := range others {
		var t []byte
		*sh(&t) = *sh(&others[j])
		if len(t) != 8 {
			return false
		}
	}
	collect(gc)
	bh := sh(&b)
	bh.Data = d
	bh.Len = len(data)
	bh.Cap = len(data)
	return same(b, data)
}

// One named view, a collection after each step.
func eachStep(i int, gc bool) bool {
	data := fresh(i)
	var b []byte
	d := sh(&data).Data
	collect(gc)
	bh := sh(&b)
	bh.Data = d
	collect(gc)
	bh.Len = len(data)
	collect(gc)
	bh.Cap = len(data)
	collect(gc)
	return same(b, data)
}

// A new view for each store, a collection after each step.
func eachStepInline(i int, gc bool) bool {
	data := fresh(i)
	var b []byte
	sh(&b).Data = sh(&data).Data
	collect(gc)
	sh(&b).Len = len(data)
	collect(gc)
	sh(&b).Cap = len(data)
	collect(gc)
	return same(b, data)
}

// The receiving variable is longer than the source, so its header is inconsistent until Len and Cap arrive.
func heldHalf(i int, gc bool) bool {
	data := fresh(i)
	b := make([]byte, 64)
	sh(&b).Data = sh(&data).Data
	collect(gc)
	sh(&b).Len = len(data)
	collect(gc)
	sh(&b).Cap = len(data)
	collect(gc)
	return same(b, data)
}

// A header half written, copied whole to a third variable, then both completed.
func copiedHalf(i int, gc bool) bool {
	data := fresh(i)
	var b, c []byte
	sh(&b).Data = sh(&data).Data
	collect(gc)
	*sh(&c) = *sh(&b)
	collect(gc)
	sh(&c).Len = len(data)
	sh(&c).Cap = len(data)
	collect(gc)
	sh(&b).Len = len(data)
	sh(&b).Cap = len(data)
	return same(b, data) && same(c, data)
}

// The same with a receiving variable whose header is inconsistent when it is copied.
func copiedHeld(i int, gc bool) bool {
	data := fresh(i)
	b := make([]byte, 64)
	var c []byte
	sh(&b).Data = sh(&data).Data
	collect(gc)
	*sh(&c) = *sh(&b)
	collect(gc)
	sh(&c).Len = len(data)
	sh(&c).Cap = len(data)
	collect(gc)
	sh(&b).Len = len(data)
	sh(&b).Cap = len(data)
	return same(b, data) && same(c, data)
}

// One goroutine stores Data and ends; the caller stores Len and Cap.
func endsBetween(i int, gc bool) bool {
	data := fresh(i)
	var b []byte
	done := make(chan bool)
	go func() {
		sh(&b).Data = sh(&data).Data
		done <- true
	}()
	<-done
	collect(gc)
	sh(&b).Len = len(data)
	sh(&b).Cap = len(data)
	return same(b, data)
}

// One goroutine reads the number and ends; the caller stores it.
func readElsewhere(i int, gc bool) bool {
	data := fresh(i)
	var b []byte
	ch := make(chan uintptr, 1)
	go func() { ch <- sh(&data).Data }()
	d := <-ch
	collect(gc)
	bh := sh(&b)
	bh.Data = d
	bh.Len = len(data)
	bh.Cap = len(data)
	return same(b, data)
}

// A goroutine reads the number, waits, and then stores it.
func parksBetween(i int, gc bool) bool {
	data := fresh(i)
	var b []byte
	gate := make(chan bool)
	done := make(chan bool)
	go func() {
		d := sh(&data).Data
		<-gate
		bh := sh(&b)
		bh.Data = d
		bh.Len = len(data)
		bh.Cap = len(data)
		done <- true
	}()
	side := make(chan bool)
	go func() { side <- sh(&others[0]).Len == 8 }()
	<-side
	collect(gc)
	gate <- true
	<-done
	return same(b, data)
}

// Five numbers read in one statement.
func fiveAtOnce(i int, gc bool) bool {
	var data [5][]byte
	var b [5][]byte
	for j := range data {
		data[j] = fresh(i + j)
	}
	sh(&b[0]).Data, sh(&b[1]).Data, sh(&b[2]).Data, sh(&b[3]).Data, sh(&b[4]).Data =
		sh(&data[0]).Data, sh(&data[1]).Data, sh(&data[2]).Data, sh(&data[3]).Data, sh(&data[4]).Data
	collect(gc)
	ok := true
	for j := range data {
		sh(&b[j]).Len = len(data[j])
		sh(&b[j]).Cap = len(data[j])
		ok = ok && same(b[j], data[j])
	}
	return ok
}

// Five numbers read into locals, then stored.
func fiveLocals(i int, gc bool) bool {
	var data [5][]byte
	var b [5][]byte
	var d [5]uintptr
	for j := range data {
		data[j] = fresh(i + j)
		d[j] = sh(&data[j]).Data
	}
	collect(gc)
	ok := true
	for j := range data {
		bh := sh(&b[j])
		bh.Data = d[j]
		bh.Len = len(data[j])
		bh.Cap = len(data[j])
		ok = ok && same(b[j], data[j])
	}
	return ok
}

type kind struct {
	name string
	f    func(int, bool) bool
}

func main() {
	for j := range others {
		others[j] = make([]byte, 8)
	}

	kinds := []kind{
		{"fifth", fifth}, {"fifth copies", fifthCopies}, {"each step", eachStep}, {"each step inline", eachStepInline},
		{"held half", heldHalf}, {"copied half", copiedHalf}, {"copied held", copiedHeld}, {"ends between", endsBetween},
		{"read elsewhere", readElsewhere}, {"parks between", parksBetween}, {"five at once", fiveAtOnce},
		{"five locals", fiveLocals},
	}

	// A collection in the round itself, at each step.
	for _, k := range kinds {
		bad := 0
		for i := 0; i < 200; i++ {
			if !k.f(i, true) {
				bad++
			}
		}
		fmt.Println(k.name, "with a collection at each step, bad rounds:", bad)
	}

	// Another goroutine collects all the time.
	var stop atomic.Bool
	done := make(chan bool)

	go func() {
		for !stop.Load() {
			runtime.GC()
		}
		done <- true
	}()

	for _, k := range kinds {
		bad := 0
		for i := 0; i < 10000; i++ {
			if !k.f(i, false) {
				bad++
			}
		}
		fmt.Println(k.name, "beside a collecting goroutine, bad rounds:", bad)
	}

	stop.Store(true)
	<-done
}
