// The pointer field of a struct reached by arithmetic from the number of a field BESIDE it (a plain field before it,
// a plain field after it, the string after it, the element before it in a slice of such structs), then read and
// written as an unsafe.Pointer word. Each unit says what the owner sees afterwards and then forces collections.
// WU=<n> runs unit n alone and prints "<n> alive" at the end.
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
	pad  uintptr
	up   unsafe.Pointer
	s    string
	tail uintptr
}

var only, _ = strconv.Atoi(os.Getenv("WU"))
var sink uintptr

func churn() {
	for i := 0; i < 3; i++ {
		junk := make([][]byte, 0, 3000)
		for j := 0; j < 3000; j++ {
			junk = append(junk, make([]byte, 64+j%512))
		}
		runtime.GC()
		runtime.KeepAlive(junk)
	}
}

var unit int

func show(label string, f func() string) {
	unit++
	if only != 0 && only != unit {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%03d %s: PANIC %v\n", unit, label, r)
		}
	}()
	fmt.Printf("%03d %s: %s\n", unit, label, f())
}

type made struct {
	h *holder
	v *int64
	q func() *unsafe.Pointer
}

func mk(route string) made {
	v := new(int64)
	*v = 5
	switch route {
	case "plain field before, plus 8":
		h := &holder{pad: 1, up: unsafe.Pointer(v), s: "s", tail: 2}
		return made{h, v, func() *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.pad)) + 8)) }}
	case "plain field before, by Offsetof":
		h := &holder{pad: 1, up: unsafe.Pointer(v), s: "s", tail: 2}
		return made{h, v, func() *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.pad)) + unsafe.Offsetof(h.up) - unsafe.Offsetof(h.pad)))
		}}
	case "plain field after, minus 24":
		h := &holder{pad: 1, up: unsafe.Pointer(v), s: "s", tail: 2}
		return made{h, v, func() *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.tail)) - 24))
		}}
	case "string field after, minus 8":
		h := &holder{pad: 1, up: unsafe.Pointer(v), s: "s", tail: 2}
		return made{h, v, func() *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.s)) - 8)) }}
	case "plain field of the element before":
		hs := make([]holder, 2)
		hs[1] = holder{pad: 1, up: unsafe.Pointer(v), s: "s", tail: 2}
		return made{&hs[1], v, func() *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&hs[0].tail)) + 16))
		}}
	case "unsafe.Add from the plain field, no number":
		h := &holder{pad: 1, up: unsafe.Pointer(v), s: "s", tail: 2}
		return made{h, v, func() *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(&h.pad), 8)) }}
	}
	panic(route)
}

func after(m made) string {
	state := "other"
	switch m.h.up {
	case unsafe.Pointer(m.v):
		state = "kept"
	case nil:
		state = "nil"
	}
	r := fmt.Sprint(state, " ", m.h.pad, " ", m.h.s, " ", m.h.tail, " ", *m.v)
	churn()
	return r
}

var ops = []struct {
	name string
	do   func(m made) string
}{
	{"load", func(m made) string { return fmt.Sprint(*m.q() == unsafe.Pointer(m.v)) }},
	{"atomic load", func(m made) string { return fmt.Sprint(atomic.LoadPointer(m.q()) == unsafe.Pointer(m.v)) }},
	{"store nil", func(m made) string { *m.q() = nil; return "stored" }},
	{"store a number", func(m made) string { *m.q() = unsafe.Pointer(uintptr(1234)); return fmt.Sprint(uintptr(m.h.up)) }},
	{"store a pointer", func(m made) string {
		w := new(int64)
		*w = 6
		*m.q() = unsafe.Pointer(w)
		churn()
		return fmt.Sprint(*(*int64)(m.h.up))
	}},
	{"atomic store nil", func(m made) string { atomic.StorePointer(m.q(), nil); return "stored" }},
	{"swap nil", func(m made) string { return fmt.Sprint(atomic.SwapPointer(m.q(), nil) == unsafe.Pointer(m.v)) }},
	{"compare and swap to nil", func(m made) string {
		return fmt.Sprint(atomic.CompareAndSwapPointer(m.q(), unsafe.Pointer(m.v), nil))
	}},
	{"write through the loaded word", func(m made) string { *(*int64)(*m.q()) = 9; return "written" }},
}

func main() {
	routes := []string{"plain field before, plus 8", "plain field before, by Offsetof", "plain field after, minus 24",
		"string field after, minus 8", "plain field of the element before", "unsafe.Add from the plain field, no number"}
	for _, route := range routes {
		for _, op := range ops {
			for _, collected := range []bool{false, true} {
				label := route + ", " + op.name
				if collected {
					label += ", after a collection"
				}
				show(label, func() string {
					m := mk(route)
					if collected {
						sink = uintptr(unsafe.Pointer(m.q()))
						churn()
					}
					r := op.do(m)
					return r + " | " + after(m)
				})
			}
		}
	}
	if only != 0 {
		churn()
		fmt.Printf("%03d alive\n", only)
	}
}
