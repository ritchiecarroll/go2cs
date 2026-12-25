// A pointer made through a number in a function that has returned, used after a collection: numbers in a slice, a
// buffer and a struct that holds references (count 1 and 200), and the word of an unsafe.Pointer variable in a field,
// a slice element and a global, loaded and stored plainly and through sync/atomic.
// WU=<n> runs unit n alone; each unit ends with forced collections.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync/atomic"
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

var gup unsafe.Pointer

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

func number(p unsafe.Pointer) unsafe.Pointer { return unsafe.Pointer(uintptr(p)) }
func same(p unsafe.Pointer) unsafe.Pointer   { return p }

type route struct {
	name string
	via  func(unsafe.Pointer) unsafe.Pointer
}

var routes = []route{{"number", number}, {"noescape", noescape}, {"same", same}}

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

var unit int

func show(label string, f func() string) {
	unit++
	if only != 0 && only != unit {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d %s: PANIC %v\n", unit, label, r)
		}
	}()
	fmt.Printf("%02d %s: %s\n", unit, label, f())
}

func elems(r route, xs []int64) []unsafe.Pointer {
	ps := make([]unsafe.Pointer, len(xs))
	for i := range xs {
		ps[i] = r.via(unsafe.Pointer(&xs[i]))
	}
	return ps
}

func bytesOf(r route, bs [][]byte) []unsafe.Pointer {
	ps := make([]unsafe.Pointer, len(bs))
	for i := range bs {
		ps[i] = r.via(unsafe.Pointer(&bs[i][9]))
	}
	return ps
}

func fields(r route, ms []*mixed) []unsafe.Pointer {
	ps := make([]unsafe.Pointer, len(ms))
	for i := range ms {
		ps[i] = r.via(unsafe.Pointer(&ms[i].n))
	}
	return ps
}

func wordOf(r route, place string, h *holder, xs []unsafe.Pointer) *unsafe.Pointer {
	switch place {
	case "field":
		return (*unsafe.Pointer)(r.via(unsafe.Pointer(&h.up)))
	case "element":
		return (*unsafe.Pointer)(r.via(unsafe.Pointer(&xs[1])))
	}
	return (*unsafe.Pointer)(r.via(unsafe.Pointer(&gup)))
}

func main() {
	for _, r := range routes {
		for _, n := range []int{1, 200} {
			tag := fmt.Sprintf("%s x%d", r.name, n)
			show(tag+" slice elements", func() string {
				xs := make([]int64, n)
				ps := elems(r, xs)
				churn()
				ok := 0
				for i, p := range ps {
					*(*int64)(p) = int64(i + 9)
				}
				churn()
				for i, p := range ps {
					if xs[i] == int64(i+9) && *(*int64)(p) == int64(i+9) {
						ok++
					}
				}
				return fmt.Sprint(ok, " of ", n)
			})
			show(tag+" bytes of buffers", func() string {
				bs := make([][]byte, n)
				for i := range bs {
					bs[i] = make([]byte, 32)
				}
				ps := bytesOf(r, bs)
				churn()
				ok := 0
				for _, p := range ps {
					*(*byte)(p) = 9
				}
				churn()
				for i, p := range ps {
					if bs[i][9] == 9 && bs[i][8] == 0 && bs[i][10] == 0 && *(*byte)(p) == 9 {
						ok++
					}
				}
				return fmt.Sprint(ok, " of ", n)
			})
			show(tag+" number fields beside references", func() string {
				ms := make([]*mixed, n)
				for i := range ms {
					ms[i] = &mixed{name: "m", n: 5}
				}
				ps := fields(r, ms)
				churn()
				ok := 0
				for _, p := range ps {
					*(*int64)(p) = 9
				}
				churn()
				for i, p := range ps {
					if ms[i].n == 9 && ms[i].name == "m" && ms[i].p == nil && *(*int64)(p) == 9 {
						ok++
					}
				}
				return fmt.Sprint(ok, " of ", n)
			})
		}
		for _, place := range []string{"field", "element", "global"} {
			tag := r.name + " " + place
			a, b := int64(5), int64(6)
			fresh := func() (*holder, []unsafe.Pointer, func() unsafe.Pointer) {
				h := &holder{pad: 7, up: unsafe.Pointer(&a), s: "s"}
				xs := []unsafe.Pointer{unsafe.Pointer(&b), unsafe.Pointer(&a), unsafe.Pointer(&b)}
				gup = unsafe.Pointer(&a)
				cur := func() unsafe.Pointer {
					switch place {
					case "field":
						return h.up
					case "element":
						return xs[1]
					}
					return gup
				}
				return h, xs, cur
			}
			beside := func(h *holder, xs []unsafe.Pointer) string {
				return fmt.Sprint(h.pad, h.s, *(*int64)(xs[0]), *(*int64)(xs[2]))
			}
			show(tag+" load", func() string {
				h, xs, _ := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				w := *q
				churn()
				return fmt.Sprint(*(*int64)(w), " ", beside(h, xs))
			})
			show(tag+" atomic load", func() string {
				h, xs, _ := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				w := atomic.LoadPointer(q)
				churn()
				return fmt.Sprint(*(*int64)(w), " ", beside(h, xs))
			})
			show(tag+" store nil", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				*q = nil
				churn()
				return fmt.Sprint(cur() == nil, " ", beside(h, xs))
			})
			show(tag+" store number", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				*q = unsafe.Pointer(uintptr(1234))
				churn()
				return fmt.Sprint(uintptr(cur()), " ", beside(h, xs))
			})
			show(tag+" store pointer", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				*q = unsafe.Pointer(&b)
				churn()
				return fmt.Sprint(*(*int64)(cur()), " ", beside(h, xs))
			})
			show(tag+" atomic store nil", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				atomic.StorePointer(q, nil)
				churn()
				return fmt.Sprint(cur() == nil, " ", beside(h, xs))
			})
			show(tag+" atomic store number", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				atomic.StorePointer(q, unsafe.Pointer(uintptr(1234)))
				churn()
				return fmt.Sprint(uintptr(cur()), " ", beside(h, xs))
			})
			show(tag+" atomic store pointer", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				atomic.StorePointer(q, unsafe.Pointer(&b))
				churn()
				return fmt.Sprint(*(*int64)(cur()), " ", beside(h, xs))
			})
			show(tag+" swap nil", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				old := atomic.SwapPointer(q, nil)
				churn()
				return fmt.Sprint(cur() == nil, *(*int64)(old), " ", beside(h, xs))
			})
			show(tag+" compare and swap to nil", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				ok := atomic.CompareAndSwapPointer(q, unsafe.Pointer(&a), nil)
				churn()
				return fmt.Sprint(ok, cur() == nil, " ", beside(h, xs))
			})
			show(tag+" compare and swap that fails", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				ok := atomic.CompareAndSwapPointer(q, unsafe.Pointer(&b), nil)
				churn()
				return fmt.Sprint(ok, *(*int64)(cur()), " ", beside(h, xs))
			})
			show(tag+" write through the loaded word", func() string {
				h, xs, cur := fresh()
				q := wordOf(r, place, h, xs)
				churn()
				*(*int64)(*q) = 9
				churn()
				v := *(*int64)(cur())
				a = 5
				return fmt.Sprint(v, " ", beside(h, xs))
			})
		}
	}
	if only != 0 {
		churn()
		fmt.Printf("%02d alive\n", only)
	}
}
