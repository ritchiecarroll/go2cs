// A stale mark: the numbers of many pointer variables are kept, the variables stay alive but collections run, plain
// storage is made afterwards and its numbers are taken in the right way, and then the OLD numbers are used: a load of
// the word and a store of nil. Go does not move the variables, so there every access is right. The last line counts
// plain words that a store through an old number changed. PW_G goroutines (1, then 8), PW_ROUNDS (10), PW_N (2000).
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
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

var sink uintptr

func round(n int, ts []tally, stray *int) {
	hs := make([]*holder, n)
	nums := make([]uintptr, n)
	for i := range n {
		v := new(int64)
		*v = int64(i) + 1
		h := &holder{pad: 7, up: unsafe.Pointer(v), s: "s"}
		hs[i] = h
		nums[i] = uintptr(unsafe.Pointer(&h.up))
	}
	for range 2 {
		junk := make([][]byte, 0, 2000)
		for j := range 2000 {
			junk = append(junk, make([]byte, 64+j%512))
		}
		runtime.GC()
		runtime.KeepAlive(junk)
	}
	bufs := make([][]uintptr, n)
	local := uintptr(0)
	for j := range bufs {
		bufs[j] = []uintptr{7777, 7777, 7777, 7777, 7777, 7777, 7777, 7777}
		local += uintptr(unsafe.Pointer(&bufs[j][0])) & 1
		try(&ts[0], func() bool {
			return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&bufs[j][3]))))) == 7777
		})
	}
	for i := range n {
		try(&ts[1], func() bool { return *(*unsafe.Pointer)(unsafe.Pointer(nums[i])) == hs[i].up })
		try(&ts[2], func() bool {
			keep := hs[i].up
			*(*unsafe.Pointer)(unsafe.Pointer(nums[i])) = nil
			ok := hs[i].up == nil
			hs[i].up = keep
			return ok
		})
		try(&ts[3], func() bool { return *(*int64)(hs[i].up) == int64(i)+1 && hs[i].pad == 7 && hs[i].s == "s" })
	}
	for j := range bufs {
		for _, w := range bufs[j] {
			if w != 7777 {
				*stray++
			}
		}
	}
	runtime.KeepAlive(hs)
	_ = local
}

func main() {
	names := []string{"plain word through a fresh number: load", "old number of a pointer variable: load",
		"old number of a pointer variable: store nil", "the variables themselves afterwards"}
	for _, gs := range []int{1, env("PW_G", 8)} {
		all := make([][]tally, gs)
		strays := make([]int, gs)
		var wg sync.WaitGroup
		for g := range gs {
			all[g] = make([]tally, len(names))
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range env("PW_ROUNDS", 10) {
					round(env("PW_N", 2000), all[g], &strays[g])
				}
			}()
		}
		wg.Wait()
		stray := 0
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
			fmt.Printf("x%d %-46s ok %6d wrong %6d refused %6d %s\n", gs, name, t.ok, t.wrong, t.refused, t.first)
		}
		for g := range gs {
			stray += strays[g]
		}
		fmt.Printf("x%d plain words changed by a store through an old number: %d\n", gs, stray)
	}
}
