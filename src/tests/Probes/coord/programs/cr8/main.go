// cr8: what ends in "Internal CLR error" with eight goroutines (the A reviewer's pw16, cut into parts by MODE).
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

type holder struct {
	pad int64
	up  unsafe.Pointer
	s   string
}

type tally struct{ ok, wrong, refused int }

var mode = os.Getenv("MODE")

func has(c string) bool { return mode == "" || strings.Contains(mode, c) }

func try(t *tally, f func() bool) {
	defer func() {
		if r := recover(); r != nil {
			t.refused++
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

func round(n int, ts []tally) {
	hs := make([]*holder, n)
	nums := make([]uintptr, n)
	for i := range n {
		v := new(int64)
		*v = int64(i) + 1
		h := &holder{pad: 7, s: "s"}
		if has("u") {
			h.up = unsafe.Pointer(v)
		}
		hs[i] = h
		if has("n") {
			nums[i] = uintptr(unsafe.Pointer(&h.up))
		}
	}
	if has("g") {
		for range 2 {
			junk := make([][]byte, 0, 2000)
			for j := range 2000 {
				junk = append(junk, make([]byte, 64+j%512))
			}
			runtime.GC()
			runtime.KeepAlive(junk)
		}
	}
	bufs := make([][]uintptr, n)
	for j := range bufs {
		bufs[j] = []uintptr{7777, 7777, 7777, 7777, 7777, 7777, 7777, 7777}
		if has("b") {
			_ = uintptr(unsafe.Pointer(&bufs[j][0])) & 1
		}
		if has("r") {
			try(&ts[0], func() bool {
				return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&bufs[j][3]))))) == 7777
			})
		}
	}
	for i := range n {
		if has("p") {
			try(&ts[1], func() bool { panic("p") })
		}
		if has("l") {
			try(&ts[1], func() bool { return *(*unsafe.Pointer)(unsafe.Pointer(nums[i])) == hs[i].up })
		}
		if has("v") && has("u") {
			try(&ts[2], func() bool { return *(*int64)(hs[i].up) == int64(i)+1 && hs[i].pad == 7 && hs[i].s == "s" })
		}
	}
	runtime.KeepAlive(hs)
}

func main() {
	gs := env("PW_G", 8)
	all := make([][]tally, gs)
	var wg sync.WaitGroup
	for g := range gs {
		all[g] = make([]tally, 3)
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range env("PW_ROUNDS", 10) {
				round(env("PW_N", 2000), all[g])
			}
		}()
	}
	wg.Wait()
	var t [3]tally
	for g := range gs {
		for i := range t {
			t[i].ok += all[g][i].ok
			t[i].wrong += all[g][i].wrong
			t[i].refused += all[g][i].refused
		}
	}
	fmt.Println("done", mode, t)
}
