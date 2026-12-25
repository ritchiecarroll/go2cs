// A pointer that went through a number, to storage of numbers and to a pointer variable, written and read with and
// without a collection between. WU=<n> runs unit n alone; each unit ends with forced collections.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"unsafe"
)

type mixed struct {
	name string
	n    int64
	p    *int64
}

type holder struct {
	pad int64
	up  unsafe.Pointer
	s   string
}

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func number(p unsafe.Pointer) unsafe.Pointer { return unsafe.Pointer(uintptr(p)) }
func same(p unsafe.Pointer) unsafe.Pointer   { return p }

var only, _ = strconv.Atoi(os.Getenv("WU"))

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

func show(n int, label string, f func() string) {
	if only != 0 && only != n {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s: PANIC %v\n", n, label, r)
		}
	}()
	fmt.Printf("%02d %s: %s\n", n, label, f())
}

func main() {
	n := 0
	for _, r := range []struct {
		name string
		via  func(unsafe.Pointer) unsafe.Pointer
	}{{"number", number}, {"noescape", noescape}, {"same", same}} {
		for _, gc := range []bool{false, true} {
			tag := r.name
			if gc {
				tag += " collected"
			}
			between := func() {
				if gc {
					churn()
				}
			}
			n++
			show(n, tag+" slice element", func() string {
				ints := make([]int64, 4)
				ints[1] = 5
				p := r.via(unsafe.Pointer(&ints[1]))
				between()
				before := *(*int64)(p)
				*(*int64)(p) = 9
				churn()
				return fmt.Sprint(before, ints[1], *(*int64)(p), ints[0], ints[2])
			})
			n++
			show(n, tag+" number field beside references", func() string {
				m := &mixed{name: "m", n: 5}
				p := r.via(unsafe.Pointer(&m.n))
				between()
				before := *(*int64)(p)
				*(*int64)(p) = 9
				churn()
				return fmt.Sprint(before, m.n, *(*int64)(p), m.name, m.p == nil)
			})
			n++
			show(n, tag+" byte of a buffer", func() string {
				buf := make([]byte, 64)
				buf[9] = 5
				p := r.via(unsafe.Pointer(&buf[9]))
				between()
				before := *(*byte)(p)
				*(*byte)(p) = 9
				churn()
				return fmt.Sprint(before, buf[9], *(*byte)(p), buf[8], buf[10])
			})
			n++
			show(n, tag+" pointer variable read", func() string {
				a := int64(5)
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				p := r.via(unsafe.Pointer(&h.up))
				between()
				w := *(*unsafe.Pointer)(p)
				return fmt.Sprint(*(*int64)(w), h.pad, h.s)
			})
			n++
			show(n, tag+" pointer variable written through its word", func() string {
				a := int64(5)
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				p := r.via(unsafe.Pointer(&h.up))
				between()
				*(*int64)(*(*unsafe.Pointer)(p)) = 9
				churn()
				return fmt.Sprint(a, *(*int64)(h.up), h.pad, h.s)
			})
			n++
			show(n, tag+" pointer variable given another pointer", func() string {
				a, b := int64(5), int64(6)
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				p := r.via(unsafe.Pointer(&h.up))
				between()
				*(*unsafe.Pointer)(p) = unsafe.Pointer(&b)
				churn()
				return fmt.Sprint(*(*int64)(h.up), h.pad, h.s)
			})
			n++
			show(n, tag+" pointer variable given a number", func() string {
				a := int64(5)
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				p := r.via(unsafe.Pointer(&h.up))
				between()
				*(*unsafe.Pointer)(p) = unsafe.Pointer(uintptr(1234))
				churn()
				return fmt.Sprint(uintptr(h.up), h.pad, h.s)
			})
			n++
			show(n, tag+" pointer variable given nil", func() string {
				a := int64(5)
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				p := r.via(unsafe.Pointer(&h.up))
				between()
				*(*unsafe.Pointer)(p) = nil
				churn()
				return fmt.Sprint(h.up == nil, h.pad, h.s)
			})
		}
	}
	if only != 0 {
		churn()
		fmt.Printf("%02d alive\n", only)
	}
}
