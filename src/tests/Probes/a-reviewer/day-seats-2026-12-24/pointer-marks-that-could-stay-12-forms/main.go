// Numbers are taken from the addresses of many pointer variables, the variables die, collections run, and plain storage
// made afterwards (a []int64, a []uintptr, a pinned []byte arena) is read and written through numbers in one
// expression, the forms that are right. Any refusal or wrong answer here is a mark that stayed on an address.
// PW_ROUNDS sets the rounds (300).
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
	"unsafe"
)

type holder struct {
	pad int64
	up  unsafe.Pointer
	s   string
}

type tally struct {
	ok, wrong, refused int
	first              string
}

func try(t *tally, f func() bool) {
	defer func() {
		if r := recover(); r != nil {
			t.refused++
			if t.first == "" {
				t.first = fmt.Sprint(r)
			}
		}
	}()
	if f() {
		t.ok++
	} else {
		t.wrong++
	}
}

func env(name string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return n
	}
	return def
}

var numbers []uintptr

// mark takes the number of the address of n pointer variables, in a struct field and in a slice element, and lets
// the variables die.
func mark(n int) {
	numbers = numbers[:0]
	xs := make([]unsafe.Pointer, n)
	for i := range n {
		v := new(int64)
		h := &holder{pad: 7, up: unsafe.Pointer(v), s: "s"}
		xs[i] = unsafe.Pointer(v)
		numbers = append(numbers, uintptr(unsafe.Pointer(&h.up)), uintptr(unsafe.Pointer(&xs[i])), uintptr(unsafe.Pointer(h)))
	}
}

func main() {
	rounds := env("PW_ROUNDS", 300)
	names := []string{"int64 element written", "int64 element read", "uintptr element as a word, plain store", "uintptr element as a word, plain load",
		"uintptr element as a word, atomic store", "uintptr element as a word, atomic load", "uintptr element, swap and compare-and-swap",
		"arena word, plain store", "arena word, plain load", "arena word, atomic store and load", "byte element written and read",
		"int64 field of a plain struct"}
	ts := make([]tally, len(names))
	var pin runtime.Pinner
	arena := make([]byte, 4096)
	pin.Pin(&arena[0])
	for r := range rounds {
		mark(200)
		runtime.GC()
		junk := make([][]byte, 0, 500)
		for j := range 500 {
			junk = append(junk, make([]byte, 64+j%512))
		}
		runtime.GC()
		ints := make([]int64, 64)
		ws := make([]uintptr, 64)
		bs := make([]byte, 64)
		type plain struct{ a, b, c int64 }
		ps := make([]*plain, 16)
		for i := range ps {
			ps[i] = &plain{}
		}
		for i := range 64 {
			v := int64(r*64 + i + 1)
			small := uintptr(1 + (r*64+i)%4000)
			try(&ts[0], func() bool {
				*(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&ints[i])))) = v
				return ints[i] == v
			})
			try(&ts[1], func() bool { return *(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&ints[i])))) == ints[i] })
			try(&ts[2], func() bool {
				*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[i])))) = unsafe.Pointer(small)
				return ws[i] == small
			})
			try(&ts[3], func() bool {
				return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[i]))))) == ws[i]
			})
			try(&ts[4], func() bool {
				atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[i])))), unsafe.Pointer(small+1))
				return ws[i] == small+1
			})
			try(&ts[5], func() bool {
				return uintptr(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[i])))))) == ws[i]
			})
			try(&ts[6], func() bool {
				old := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[i])))), unsafe.Pointer(small))
				ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[i])))), unsafe.Pointer(small), unsafe.Pointer(small+2))
				return uintptr(old) == small+1 && ok && ws[i] == small+2
			})
			off := uintptr(8 * (i * 7 % 500))
			try(&ts[7], func() bool {
				*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&arena[0])) + off)) = unsafe.Pointer(small)
				return uintptr(arena[off])|uintptr(arena[off+1])<<8 == small && arena[off+2] == 0
			})
			try(&ts[8], func() bool {
				return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&arena[0])) + off))) == small
			})
			try(&ts[9], func() bool {
				atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&arena[0]))+off)), unsafe.Pointer(small+3))
				return uintptr(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&arena[0]))+off)))) == small+3
			})
			try(&ts[10], func() bool {
				*(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&bs[i])))) = byte(i)
				return bs[i] == byte(i) && *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&bs[i])))) == byte(i)
			})
			try(&ts[11], func() bool {
				p := ps[i%16]
				*(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&p.b)))) = v
				return p.b == v && p.a == 0 && p.c == 0
			})
		}
		runtime.KeepAlive(junk)
	}
	pin.Unpin()
	for i, n := range names {
		fmt.Printf("%-44s ok %6d wrong %6d refused %6d %s\n", n, ts[i].ok, ts[i].wrong, ts[i].refused, ts[i].first)
	}
	fmt.Println("numbers taken a round:", len(numbers))
}
