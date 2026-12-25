// Eight goroutines take numbers from the addresses of pointer variables and use the word forms at once: forms with no
// number, forms through a number over plain storage, and forms through a number over a pointer variable. One line a
// form: how many answered as Go, answered otherwise, or were refused. PW_G goroutines (8), PW_N rounds each (3000).
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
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

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

var names = []string{
	"no number: load",
	"no number: store pointer",
	"no number: atomic store, load, swap, CAS",
	"plain storage through a number: int64 element",
	"plain storage through a number: uintptr word",
	"noescape in one expression: load",
	"noescape in one expression: atomic store pointer",
	"through a number: load",
	"through a number: atomic load",
	"through a number: store nil",
	"through a number: atomic store nil",
	"the number of a pointer variable's address, twice the same",
	"taken in one goroutine, used in another: no number",
	"taken in one goroutine, used in another: the number",
}

func work(g, n int, ts []tally) {
	ints := make([]int64, 16)
	ws := make([]uintptr, 16)
	var keep []*holder
	for i := range n {
		a, b := new(int64), new(int64)
		*a, *b = int64(g*1_000_000+i), int64(g*1_000_000+i+500_000)
		h := &holder{pad: 7, up: unsafe.Pointer(a), s: "s"}
		keep = append(keep, h)
		if len(keep) > 64 {
			keep = keep[:0]
		}
		try(&ts[0], func() bool { return *(*int64)(*(*unsafe.Pointer)(unsafe.Pointer(&h.up))) == *a })
		try(&ts[1], func() bool {
			*(*unsafe.Pointer)(unsafe.Pointer(&h.up)) = unsafe.Pointer(b)
			ok := h.up == unsafe.Pointer(b)
			h.up = unsafe.Pointer(a)
			return ok
		})
		try(&ts[2], func() bool {
			q := (*unsafe.Pointer)(unsafe.Pointer(&h.up))
			atomic.StorePointer(q, unsafe.Pointer(b))
			l := atomic.LoadPointer(q)
			old := atomic.SwapPointer(q, unsafe.Pointer(a))
			ok := atomic.CompareAndSwapPointer(q, unsafe.Pointer(a), unsafe.Pointer(b))
			r := l == unsafe.Pointer(b) && old == unsafe.Pointer(b) && ok && h.up == unsafe.Pointer(b)
			h.up = unsafe.Pointer(a)
			return r
		})
		try(&ts[3], func() bool {
			k := i % 16
			*(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&ints[k])))) = int64(i)
			return ints[k] == int64(i)
		})
		try(&ts[4], func() bool {
			k := i % 16
			small := uintptr(1 + i%4000)
			atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[k])))), unsafe.Pointer(small))
			return ws[k] == small && uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&ws[k]))))) == small
		})
		try(&ts[5], func() bool { return *(*unsafe.Pointer)(noescape(unsafe.Pointer(&h.up))) == unsafe.Pointer(a) })
		try(&ts[6], func() bool {
			atomic.StorePointer((*unsafe.Pointer)(noescape(unsafe.Pointer(&h.up))), unsafe.Pointer(b))
			ok := h.up == unsafe.Pointer(b)
			h.up = unsafe.Pointer(a)
			return ok
		})
		try(&ts[7], func() bool {
			return *(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.up)))) == unsafe.Pointer(a)
		})
		try(&ts[8], func() bool {
			return atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.up))))) == unsafe.Pointer(a)
		})
		try(&ts[9], func() bool {
			*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.up)))) = nil
			ok := h.up == nil
			h.up = unsafe.Pointer(a)
			return ok
		})
		try(&ts[10], func() bool {
			atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.up)))), nil)
			ok := h.up == nil
			h.up = unsafe.Pointer(a)
			return ok
		})
		try(&ts[11], func() bool {
			return uintptr(unsafe.Pointer(&h.up)) == uintptr(unsafe.Pointer(&h.up)) && h.pad == 7 && h.s == "s"
		})
		if i%500 == 499 {
			runtime.GC()
		}
	}
	runtime.KeepAlive(keep)
}

func main() {
	gs, n := env("PW_G", 8), env("PW_N", 3000)
	all := make([][]tally, gs)
	var wg sync.WaitGroup
	for g := range gs {
		all[g] = make([]tally, len(names))
		wg.Add(1)
		go func() {
			defer wg.Done()
			work(g, n, all[g])
		}()
	}
	wg.Wait()
	// One goroutine takes the address and its number, another uses them.
	type sent struct {
		q *unsafe.Pointer
		n uintptr
		a *int64
		h *holder
	}
	ch := make(chan sent, 16)
	cross := make([]tally, len(names))
	go func() {
		for i := range n {
			a := new(int64)
			*a = int64(i)
			h := &holder{pad: 7, up: unsafe.Pointer(a), s: "s"}
			ch <- sent{(*unsafe.Pointer)(unsafe.Pointer(&h.up)), uintptr(unsafe.Pointer(&h.up)), a, h}
		}
		close(ch)
	}()
	for s := range ch {
		try(&cross[12], func() bool { return *s.q == unsafe.Pointer(s.a) && atomic.LoadPointer(s.q) == unsafe.Pointer(s.a) })
		try(&cross[13], func() bool { return *(*unsafe.Pointer)(unsafe.Pointer(s.n)) == unsafe.Pointer(s.a) && s.h.pad == 7 })
	}
	all = append(all, cross)
	gs++
	for i, name := range names {
		var t tally
		for g := range gs {
			t.ok += all[g][i].ok
			t.wrong += all[g][i].wrong
			t.refused += all[g][i].refused
			if t.first == "" {
				t.first = all[g][i].first
			}
		}
		fmt.Printf("%-58s ok %6d wrong %6d refused %6d %s\n", name, t.ok, t.wrong, t.refused, t.first)
	}
}
